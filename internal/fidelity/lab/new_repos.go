package lab

import (
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/story"
)

// The repositories new-repos creates (and deletes).
const (
	CapEmpty = Org + "/cap-empty-20261202t040356z"
	CapInit  = Org + "/cap-init-20261202t040356z"
)

// newRepos is captures/20261202T040356Z-new-repos: admin creates a public
// empty repository and a private auto_init one, pushes a first commit to the
// empty one, labels an issue in the other and deletes the labels, then
// deletes both repositories.
//
// Left out (card 033): the twin has no issues but pull requests, no label
// deletion and no repository deletion, so the "capture" label (created
// 04:04:44 and deleted 04:04:48, seen only on issue #1), issue #1 (04:04:45)
// and the label deletions are left out, and both repositories stay in the lab
// after 04:04:54. GitHub's default labels aren't made either: the twin makes
// none.
func newRepos() []act {
	return []act{
		{dec2(4, 3, 56), func(w *story.World) {
			w.Do(Admin, orgdomain.RepoCreated{Owner: Org, Name: "cap-empty-20261202t040356z", Visibility: orgdomain.Public})
		}},
		// Private on GitHub Free: no wiki (has_wiki false), as repo() does.
		{dec2(4, 4, 7), func(w *story.World) {
			w.Do(Admin, orgdomain.RepoCreated{Owner: Org, Name: "cap-init-20261202t040356z", Visibility: orgdomain.Private, AutoInit: true})
			no := false
			w.Do(Admin, orgdomain.RepoSettingsChanged{Repo: CapInit, HasWiki: &no})
		}},
		{dec2(4, 4, 37), func(w *story.World) {
			contentsPush(w, CapEmpty, Admin, "main", "", "First", "README.md", "hi\n", dec2(4, 4, 36))
		}},
	}
}
