// Package projection is the SQLite read model of the event log: the tables
// the GraphQL and REST APIs read, kept in step one event per tick.
//
// The engine here knows nothing about GitHub. A Module owns a domain's tables,
// the event types it applies and the systems that compute its derived state;
// orgproj is the organisation domain's module, and the pull request domain
// (card 017) adds another. Projection is an eventlog.Observer, so the log
// applies each event to it before recording the event, and an error from it
// breaks the log: the projection is the one fallible observer.
//
// One tick is: apply the event (the module that owns its type), then run
// every module's systems in order, all in one transaction. A failure rolls the
// transaction back, so the database never holds half a tick. Nothing else
// writes to the database.
//
// What a read sees is what the log has admitted. The log holds future-dated
// events in its schedule and only admits (and so applies) them when the clock
// reaches them, so the projection holds exactly what is visible at the
// clock's now. A server must call Log.Visible (or SetClock and AdvanceClock)
// before reading, so a wall clock's due events are admitted first.
//
// Like the log, a Projection is not safe for concurrent use.
package projection

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"

	// The pure Go SQLite driver, no cgo.
	_ "modernc.org/sqlite"
)

// Sentinel errors.
var (
	// ErrOutOfOrder means an event arrived that isn't the next in sequence.
	ErrOutOfOrder = errors.New("event out of sequence order")
	// ErrNoModule means no module applies the event's type.
	ErrNoModule = errors.New("no module applies this event type")
	// ErrDuplicateType means two modules claim one event type.
	ErrDuplicateType = errors.New("event type claimed by two modules")
	// ErrApply means a module failed to apply an event.
	ErrApply = errors.New("apply event")
	// ErrSystem means a system failed.
	ErrSystem = errors.New("system")
	// ErrDatabase means a SQLite operation failed.
	ErrDatabase = errors.New("database")
)

// Module is one domain's part of the projection.
type Module interface {
	// Name identifies the module in errors.
	Name() string
	// Types lists the event types the module applies.
	Types() []eventlog.Type
	// Schema is the module's DDL: CREATE TABLE and CREATE INDEX statements,
	// run in order when the projection is created or rebuilt. Tables use
	// foreign keys, so list a table after the ones it references.
	Schema() []string
	// Apply records the direct effect of an event of one of the module's
	// types: the rows it creates and the fields it sets from the payload.
	// Derived state is not computed here but by a system.
	Apply(ctx context.Context, tx *sql.Tx, ev eventlog.Event) error
	// Systems are the module's derived-state systems, in the order they run.
	Systems() []System
}

// System computes derived state after an event is applied, in the same tick:
// counts, effective permissions, timestamps. It sees every event, including
// other modules', and does nothing for the ones it doesn't care about.
// Brute-force recalculation from the tables is fine at test scale.
type System struct {
	Name string
	Run  func(ctx context.Context, tx *sql.Tx, ev eventlog.Event) error
}

// Projection is the SQLite database and the modules that fill it. Create one
// with New.
type Projection struct {
	modules []Module
	byType  map[eventlog.Type]Module
	db      *sql.DB
	applied int64
}

var _ eventlog.Observer = (*Projection)(nil)

// New returns an empty projection of the given modules, in an in-memory
// database. Subscribe it to the log, then feed it the events the log already
// holds (Log.Events) or call Rebuild with them.
func New(modules ...Module) (*Projection, error) {
	p := &Projection{modules: modules, byType: map[eventlog.Type]Module{}}
	for _, m := range modules {
		for _, typ := range m.Types() {
			if other, dup := p.byType[typ]; dup {
				return nil, fmt.Errorf("%w: %s (%s and %s)", ErrDuplicateType, typ, other.Name(), m.Name())
			}
			p.byType[typ] = m
		}
	}
	db, err := p.open(context.Background())
	if err != nil {
		return nil, err
	}
	p.db = db
	return p, nil
}

// open creates an empty database with every module's schema.
func (p *Projection) open(ctx context.Context) (*sql.DB, error) {
	// One in-memory database lives in one connection, so the pool holds exactly
	// one, which never expires. That also serialises every statement, which is
	// the single-writer rule. Rows must be fully read (and closed) before the
	// next statement runs.
	db, err := sql.Open("sqlite", "file::memory:?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, fmt.Errorf("%w: open: %w", ErrDatabase, err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(0)
	db.SetConnMaxIdleTime(0)
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("%w: begin: %w", ErrDatabase, err), db.Close())
	}
	if err := p.createSchema(ctx, tx); err != nil {
		return nil, errors.Join(err, tx.Rollback(), db.Close())
	}
	if err := tx.Commit(); err != nil {
		return nil, errors.Join(fmt.Errorf("%w: commit schema: %w", ErrDatabase, err), db.Close())
	}
	return db, nil
}

func (p *Projection) createSchema(ctx context.Context, tx *sql.Tx) error {
	stmts := []string{`CREATE TABLE meta (key TEXT PRIMARY KEY, value INTEGER NOT NULL) STRICT`,
		`INSERT INTO meta (key, value) VALUES ('applied_seq', 0)`}
	for _, m := range p.modules {
		stmts = append(stmts, m.Schema()...)
	}
	for _, s := range stmts {
		if _, err := tx.ExecContext(ctx, s); err != nil {
			return fmt.Errorf("%w: schema: %w: %s", ErrDatabase, err, s)
		}
	}
	return nil
}

// Observe implements eventlog.Observer: one event, one tick, one transaction.
func (p *Projection) Observe(ev eventlog.Event) error {
	ctx := context.Background()
	tx, err := p.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("%w: begin: %w", ErrDatabase, err)
	}
	if err := p.tick(ctx, tx, ev); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("%w: commit: %w", ErrDatabase, err)
	}
	p.applied = ev.Seq
	return nil
}

// tick applies one event and runs the systems, inside tx.
func (p *Projection) tick(ctx context.Context, tx *sql.Tx, ev eventlog.Event) error {
	if want := p.applied + 1; ev.Seq != want {
		return fmt.Errorf("%w: got %d, want %d", ErrOutOfOrder, ev.Seq, want)
	}
	m, ok := p.byType[ev.Type()]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNoModule, ev.Type())
	}
	if err := m.Apply(ctx, tx, ev); err != nil {
		return fmt.Errorf("%w: event %d (%s): %s: %w", ErrApply, ev.Seq, ev.Type(), m.Name(), err)
	}
	for _, mod := range p.modules {
		for _, s := range mod.Systems() {
			if err := s.Run(ctx, tx, ev); err != nil {
				return fmt.Errorf("%w: event %d (%s): %s.%s: %w", ErrSystem, ev.Seq, ev.Type(), mod.Name(), s.Name, err)
			}
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE meta SET value = ? WHERE key = 'applied_seq'`, ev.Seq); err != nil {
		return fmt.Errorf("%w: record sequence: %w", ErrDatabase, err)
	}
	return nil
}

// Rebuild replaces the database with one built from events, which must be the
// log's recorded events from sequence 1 (Log.Events). It builds a fresh
// database and swaps it in only if every event applies, so a failure leaves
// the projection as it was. The result is identical to applying the events
// one by one: that is what the tests check.
func (p *Projection) Rebuild(events []eventlog.Event) error {
	ctx := context.Background()
	fresh := &Projection{modules: p.modules, byType: p.byType}
	db, err := fresh.open(ctx)
	if err != nil {
		return err
	}
	fresh.db = db
	for _, ev := range events {
		if err := fresh.Observe(ev); err != nil {
			return errors.Join(fmt.Errorf("rebuild: %w", err), db.Close())
		}
	}
	old := p.db
	p.db, p.applied = db, fresh.applied
	if err := old.Close(); err != nil {
		return fmt.Errorf("%w: close old database: %w", ErrDatabase, err)
	}
	return nil
}

// Applied is the sequence number of the last event applied, 0 for none.
func (p *Projection) Applied() int64 { return p.applied }

// DB is the database, for reads. Readers must not write: only Observe and
// Rebuild change it. It changes identity when Rebuild swaps it, so don't hold
// on to it across a rebuild.
func (p *Projection) DB() *sql.DB { return p.db }

// Close releases the database.
func (p *Projection) Close() error {
	if err := p.db.Close(); err != nil {
		return fmt.Errorf("%w: close: %w", ErrDatabase, err)
	}
	return nil
}

// EventTypes lists every event type the projection applies, sorted.
func (p *Projection) EventTypes() []eventlog.Type {
	return slices.Sorted(maps.Keys(p.byType))
}
