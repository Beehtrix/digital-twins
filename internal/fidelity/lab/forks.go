package lab

import (
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/story"
)

const (
	forkBranch = "capture/fork-20261202T041227Z"
	forkFile   = forkBranch + ".txt"
	// Fork is admin's fork of sandbox-a.
	Fork = Admin + "/sandbox-a"
)

// forks is captures/20261202T041227Z-forks: admin forks sandbox-a, pushes a
// branch to the fork, opens sandbox-a #11 from it, pushes again, closes it
// and deletes the fork.
//
// Stand-ins (card 037): the twin can't open a pull request whose head is in
// a fork, so #11's head is a branch of the same name in sandbox-a, pushed
// with the same commits at the same moments as the fork's. A fork starts from
// its source's initial commit in the twin, not its default branch's tip.
func forks() []act {
	push := func(w *story.World, repo, from, message, content string, at [3]int) {
		contentsPush(w, repo, Admin, forkBranch, from, message, forkFile, content, dec2(at[0], at[1], at[2]))
	}
	acts := []act{
		{dec2(4, 12, 28), func(w *story.World) {
			w.Do(Admin, orgdomain.RepoForked{Source: SandboxA, Owner: Admin, Name: "sandbox-a"})
		}},
		{dec2(4, 12, 42), func(w *story.World) {
			push(w, Fork, "main", "From the fork", "from a fork\n", [3]int{4, 12, 42})
			push(w, SandboxA, "main", "From the fork", "from a fork\n", [3]int{4, 12, 42})
		}},
	}
	acts = append(acts, openPR(SandboxA, Admin, "Capture: from a fork", forkBranch, 11, dec2(4, 12, 43))...)
	return append(acts,
		act{dec2(4, 13, 5), func(w *story.World) {
			push(w, Fork, "", "Again", "from a fork\nagain\n", [3]int{4, 13, 4})
			push(w, SandboxA, "", "Again", "from a fork\nagain\n", [3]int{4, 13, 4})
		}},
		act{dec2(4, 13, 16), func(w *story.World) { w.Repo(SandboxA).PR(11).By(Admin).Close() }},
		act{dec2(4, 13, 17), func(w *story.World) { w.Repo(Fork).By(Admin).Delete() }},
	)
}
