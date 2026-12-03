package lab

import (
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/story"
)

// throwawayRepoOf is throwawayRepo with the visibility chosen: the git
// captures (card 051) also use a private repository. What the captures did
// inside it (blobs, trees, commits, refs, tags, pushes) is not told: the twin
// has no git database writes yet, so reads of it are declared
// (declarations_051_milestone3.go) until milestone 3 is implemented.
func throwawayRepoOf(name, description string, vis orgdomain.Visibility, created, collaborator, deleted time.Time) []act {
	full := Org + "/" + name
	return []act{
		{created, func(w *story.World) {
			w.Do(Admin, orgdomain.RepoCreated{Owner: Org, Name: name, Visibility: vis, AutoInit: true, Description: description})
			no := false
			w.Do(Admin, orgdomain.RepoSettingsChanged{Repo: full, HasWiki: &no})
		}},
		{collaborator, func(w *story.World) {
			w.Do(Admin, orgdomain.CollaboratorAdded{Repo: full, User: Bravo, Permission: orgdomain.Write})
		}},
		{deleted, func(w *story.World) { w.Repo(full).By(Admin).Delete() }},
	}
}

// gitREST is captures/20261203T153415Z-git-rest: a public and a private
// throwaway repository, both API versions.
func gitREST() []act {
	return append(
		throwawayRepoOf("cap-git-20261203t153415z", "Throwaway repository for the git database capture", orgdomain.Public, dec3at(34, 18), dec3at(34, 25), dec3at(47, 3)),
		throwawayRepoOf("cap-git-20261203t153415z-priv", "", orgdomain.Private, dec3at(34, 23), dec3at(34, 27), dec3at(47, 4))...)
}
