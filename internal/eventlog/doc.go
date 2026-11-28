// Package eventlog is the twin's event log: the one place events are appended.
//
// An event records a cause ("comment posted"), never an effect. Every event
// has a sequence number (monotonic, from 1, the only ordering that matters), a
// timestamp from the simulated clock (whole seconds, UTC, never decreasing as
// the sequence rises), an actor and a typed payload. Every source of events
// (the seed file, the control endpoints, later API writes and git hooks) goes
// through Log.Append or Log.Load, which share one admission path, so nothing
// reaches the projection unvalidated.
//
// # Domains
//
// The log knows nothing about GitHub. Each GitHub domain is a Domain: the
// payload types it owns, a Check that validates an event against the log so
// far (references exist, the actor exists, the cause is allowed), and an Apply
// that records an admitted event in the domain's validation state. Domains
// register with New. The organisation domain is internal/eventlog/orgdomain;
// the pull request domain follows the same pattern and takes the organisation
// domain as a dependency for repository and permission questions.
//
// That validation state is only an index the domain needs to answer "is this
// cause allowed now". The projection (card 007) is a separate consumer of the
// log and the source of everything served.
//
// # Clock
//
// The log takes a Clock (internal/clock has the manual, fixed-step and wall
// modes). An event dated after the clock's now is scheduled, and only
// sequenced and validated when the clock reaches it (SetClock, AdvanceClock, Visible), so
// "the events visible at now" are exactly the recorded ones. A Log is not safe
// for concurrent use: the twin has a single writer.
package eventlog
