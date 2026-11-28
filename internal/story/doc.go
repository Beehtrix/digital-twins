// Package story is a fluent builder for event stories: the small, readable
// worlds that tests and the seed file are made of.
//
//	w := story.New(t0)
//	w.User("alice")
//	acme := w.Org("acme", "alice")
//	acme.Member("bob").Public()
//	acme.Repo("api").Private().Collaborator("bob", orgdomain.Write)
//	jsonl, err := w.JSONL()
//
// # One validation
//
// The builder has no rules of its own. Every step appends an event to a real
// eventlog.Log with the organisation domain's validation, exactly as the seed
// loader and the control plane do. A story that GitHub would refuse (a
// collaborator who doesn't exist, a member who isn't invited, a timestamp that
// goes backwards) fails, and the error wraps the log's own sentinel, so
// errors.Is(err, eventlog.ErrReference) works.
//
// # Failing loudly
//
// A fluent chain has no place to return an error, so the first failure is
// remembered and every later step does nothing (one mistake isn't buried
// under the errors it causes). Err reports it, and so does everything that
// reads the story out: Events, Log, Save and JSONL. Tests can call Check to
// fail at once.
//
// # Handles, and creation that waits
//
// User, Org, Repo and App return handles. A handle that creates something
// (User, Org, Repo, App) holds its creation event back so the chain can
// configure it first: Repo("api").Private().AutoInit(). The event is emitted
// when the next step of the world happens, or when the story is read out, so
// events are in the order the code is written. Once created, a thing can only
// be changed by events (SetVisibility, Archive), and a creation modifier called
// after that fails the story.
//
// # Time
//
// The builder keeps a cursor, the time of the next event. It starts at the
// time given to New and moves forward by the step (one second, as the
// default fixed-step clock does) after each event. At sets it; Wait moves it;
// Step changes the step (0 for same-second ties). The log refuses a cursor
// that moves behind an event already recorded. There is no clock, so a story
// dated in the future is simply recorded: scheduling is for loading a seed
// under a clock.
//
// # Actors
//
// Each handle acts as the right actor by default: a user as themselves, an
// organisation as the owner who created it (change it with By), a bot's
// token as the harness. By on a handle changes who acts for its later events.
// Do appends any event of any domain as any actor, which is how causes
// without a method here, and a later domain's, are written.
//
// Card 017 adds the pull request domain: its handles follow the same pattern
// (PR(42).By("alice").At(t0).Review(...)) and its domain is added to New's
// default factory, with WithFactory for stories that need another.
package story
