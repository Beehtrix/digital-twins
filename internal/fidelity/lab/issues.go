package lab

import (
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/story"
)

// dec3at is a moment on 2026-12-03 between 15:00 and 16:00, the hour of the issue captures.
func dec3at(minute, second int) time.Time {
	return time.Date(2026, time.December, 3, 15, minute, second, 0, time.UTC)
}

// throwawayRepo is a public repository admin created with a README and no
// wiki, gave bravo write on, and deleted: the lifecycle the issue captures
// (card 050) run in. What the issues in it did is not told: the twin has no
// plain issues (backlog: issues-domain), so reads of them are declared
// (declarations_050_milestone2.go) until milestone 2 is implemented.
func throwawayRepo(name, description string, created, collaborator, deleted time.Time) []act {
	full := Org + "/" + name
	return []act{
		{created, func(w *story.World) {
			no := false
			w.Do(Admin, orgdomain.RepoCreated{Owner: Org, Name: name, Visibility: orgdomain.Public, AutoInit: true, Description: description, HasWiki: &no})
		}},
		{collaborator, func(w *story.World) {
			w.Do(Admin, orgdomain.CollaboratorAdded{Repo: full, User: Bravo, Permission: orgdomain.Write})
		}},
		{deleted, func(w *story.World) { w.Repo(full).By(Admin).Delete() }},
	}
}

// issuesGraphQL is captures/20261203T150556Z-issues-graphql: two throwaway
// repositories, the second to transfer an issue to.
//
// The creations are at their 201s' Dates (15:05:59 and 15:06:04), where the
// replay sends them (card 072), not their created_at three seconds before;
// the deletions (the capture's EXIT trap) weren't recorded, and come after
// its last step.
func issuesGraphQL() []act {
	return append(
		throwawayRepo("cap-gqli-20261203t150556z", "Throwaway repository for the issues GraphQL capture", dec3at(5, 59), dec3at(6, 6), dec3at(11, 31)),
		throwawayRepo("cap-gqli2-20261203t150556z", "Throwaway repository to transfer to", dec3at(6, 4), dec3at(6, 8), dec3at(11, 32))...)
}

// issuesREST is captures/20261203T151350Z-issues-rest: one throwaway
// repository, both API versions, created at its 201's Date as issuesGraphQL's
// are.
func issuesREST() []act {
	return throwawayRepo("cap-iss-20261203t151350z", "Throwaway repository for the issues capture", dec3at(13, 53), dec3at(13, 55), dec3at(26, 52))
}
