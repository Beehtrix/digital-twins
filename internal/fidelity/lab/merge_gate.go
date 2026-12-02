package lab

import "github.com/jay-aye-see-kay/digital-twins/internal/story"

const (
	mergeGateBranch = "capture/merge-20261202T040121Z"
	mergeGateFile   = mergeGateBranch + ".txt"
)

// mergeGate is captures/20261202T040121Z-merge-gate: sandbox-b #2 under a
// rule requiring one approval, refused merges, main moving under it (once
// cleanly, once into a conflict), bravo's approval and a head push that
// leaves the conflict.
//
// The merge attempts (405, 409, 422) are refusals: they change nothing on
// GitHub, so nothing stands for them, and the replay skips writes. Branch
// protection is the twin's review rule (as in reviewDecision), and removing
// it the rule requiring nothing. Mergeability is seeded, as in the earlier
// chapters, when GitHub first showed it: the twin doesn't test merges or
// notice the base moving (card 031).
func mergeGate() []act {
	b := func(w *story.World) *story.RepoRef { return w.Repo(SandboxB) }
	pr := func(w *story.World, who string) *story.PR { return w.Repo(SandboxB).PR(2).By(who) }
	acts := []act{
		{dec2(4, 1, 22), func(w *story.World) { b(w).By(Admin).RequireReviews("main", 1, false) }},
		{dec2(4, 1, 25), func(w *story.World) {
			contentsPush(w, SandboxB, Alpha, mergeGateBranch, "main", "Add the merge file", mergeGateFile, "one\ntwo\nthree\n", dec2(4, 1, 25))
		}},
	}
	acts = append(acts, openPR(SandboxB, Alpha, "Capture: merge gate", mergeGateBranch, 2, dec2(4, 1, 26))...)
	return append(acts,
		// 04:01:55 to 04:02:01: bravo and alpha refused for want of an
		// approval, a wrong sha, a bad merge_method.
		act{dec2(4, 2, 4), func(w *story.World) {
			contentsPush(w, SandboxB, Admin, "main", "", "Move main", "capture/base-20261202T040121Z.txt", "unrelated\n", dec2(4, 2, 3))
		}},
		act{dec2(4, 2, 34), func(w *story.World) {
			contentsPush(w, SandboxB, Admin, "main", "", "Move main", mergeGateFile, "one\nTWO\nthree\n", dec2(4, 2, 33))
		}},
		// GitHub's GraphQL first read CONFLICTING at 04:02:36.
		act{dec2(4, 2, 36), func(w *story.World) { pr(w, Alpha).Mergeability(true) }},
		// 04:03:00 bravo refused: the conflict.
		act{dec2(4, 3, 2), func(w *story.World) { pr(w, Bravo).Approve("") }},
		// 04:03:09 and 04:03:10 bravo and admin refused: the conflict.
		act{dec2(4, 3, 12), func(w *story.World) {
			contentsPush(w, SandboxB, Alpha, mergeGateBranch, "", "Resolve", mergeGateFile, "one\nTWO\nthree\nfour\n", dec2(4, 3, 12))
		}},
		// 04:03:39 bravo refused: a bad merge_method again.
		act{dec2(4, 3, 40), func(w *story.World) { pr(w, Alpha).Close() }},
		act{dec2(4, 3, 42), func(w *story.World) { b(w).By(Admin).RequireReviews("main", 0, false) }},
		act{dec2(4, 3, 42), func(w *story.World) { pr(w, Alpha).DeleteHeadBranch() }},
	)
}
