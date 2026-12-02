package lab

import "github.com/jay-aye-see-kay/digital-twins/internal/story"

const (
	reviewExtrasBranch = "capture/review-extras-20261202T040836Z"
	reviewExtrasFile   = reviewExtrasBranch + ".txt"
)

// reviewExtras is captures/20261202T040836Z-review-extras: sandbox-a #10
// with a pending review submitted later, a file-level and a multi-line
// comment, a pending review deleted, and a change request dismissed.
//
// Left out (card 034): the twin has no pending reviews or file-level
// comments. bravo's review is told as submitted at 04:09:11, with the line
// comment it held since 04:08:48 (pending, only bravo saw it). admin's
// file-level comment (04:09:24) is left out, and so is admin's pending
// review (04:09:50, deleted 04:10:01), which only admin could see.
func reviewExtras() []act {
	pr := func(w *story.World, who string) *story.PR { return w.Repo(SandboxA).PR(10).By(who) }
	var rc *story.Review
	acts := []act{{dec2(4, 8, 39), func(w *story.World) {
		contentsPush(w, SandboxA, Alpha, reviewExtrasBranch, "main", "Add the file", reviewExtrasFile, "1\n2\n3\n4\n5\n6\n7\n8\n", dec2(4, 8, 38))
	}}}
	acts = append(acts, openPR(SandboxA, Alpha, "Capture: review extras", reviewExtrasBranch, 10, dec2(4, 8, 40))...)
	return append(acts,
		act{dec2(4, 9, 11), func(w *story.World) {
			pr(w, Bravo).ReviewComment("Submitted body", story.Inline(reviewExtrasFile, 2, "Pending line"))
		}},
		act{dec2(4, 9, 38), func(w *story.World) {
			pr(w, Admin).ReviewComment("", story.InlineRange(reviewExtrasFile, 3, 5, "Three lines"))
		}},
		act{dec2(4, 10, 13), func(w *story.World) { rc = pr(w, Bravo).RequestChanges("Change it") }},
		act{dec2(4, 10, 26), func(w *story.World) { rc.By(Admin).Dismiss("Not needed") }},
		act{dec2(4, 10, 38), func(w *story.World) { pr(w, Alpha).Close() }},
		act{dec2(4, 10, 39), func(w *story.World) { pr(w, Alpha).DeleteHeadBranch() }},
	)
}
