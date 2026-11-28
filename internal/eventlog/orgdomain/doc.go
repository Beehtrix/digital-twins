// Package orgdomain is the organisation domain's contribution to the event
// log: the causes in docs/domain.md (users, organisations, membership,
// repositories, collaborators, Apps and their installations), and the rules
// for admitting them.
//
// # Adding an event type
//
// A payload is a plain struct that names its type and knows its own rules:
//
//	type Thing struct { ... }                        // JSON tags in snake_case
//	func (Thing) EventType() eventlog.Type { ... }   // the type name
//	func (p Thing) check(d *Domain, ev eventlog.Event) error  // validate, read-only
//	func (p Thing) apply(d *Domain, ev eventlog.Event)        // record in the index
//
// then list it in Domain.Payloads. Card 017 adds the pull request domain the
// same way, in its own package, taking a *Domain to ask about repositories and
// permissions (Domain.Permission, Domain.ActorExists).
//
// # State
//
// Domain keeps an index of what the log so far says exists: just enough to
// answer "is this cause allowed now". It is not the projection and is never
// served; derived state (counts, timestamps, viewer permissions across all
// repositories) is computed by the projection in the tick.
//
// Logins, repository names and App slugs are case-insensitive, as on GitHub,
// and keep the case they were created with.
package orgdomain
