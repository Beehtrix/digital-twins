package lab

import (
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/story"
)

// orgReads is captures/20261202T041114Z-org-reads: organisation reads by
// each viewer, then charlie invited to private-collab as a read outside
// collaborator, accepting, and removed.
//
// Left out (card 036): the twin has no repository invitations, so charlie is
// granted read when the invitation is accepted (04:11:51), and the pending
// invitation (04:11:44 to 04:11:51) isn't there.
func orgReads() []act {
	return []act{
		{dec2(4, 11, 51), func(w *story.World) {
			w.Do(Admin, orgdomain.CollaboratorAdded{Repo: PrivateCollab, User: Charlie, Permission: orgdomain.Read})
		}},
		{dec2(4, 12, 2), func(w *story.World) {
			w.Do(Admin, orgdomain.CollaboratorRemoved{Repo: PrivateCollab, User: Charlie})
		}},
	}
}
