package lab

import (
	"strings"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/story"
)

const (
	pushLagBranch = "capture/lag-20261202T040335Z"
	pushLagFile   = pushLagBranch + ".txt"
)

// pushLag is captures/20261202T040335Z-push-lag: sandbox-a #9 and three
// pushes through the contents API, each read back for 8 s. Each push is at
// the contents API's answer, as in the earlier chapters; when it reached the
// pull request on GitHub is what card 032 models.
func pushLag() []act {
	pr := func(w *story.World) *story.PR { return w.Repo(SandboxA).PR(9).By(Alpha) }
	// Push n writes n lines of "a", the last without a newline (the first
	// push's one line has one).
	push := func(n int, at, committed time.Time) act {
		return act{at, func(w *story.World) {
			content := strings.TrimSuffix(strings.Repeat("a\n", n), "\n")
			contentsPush(w, SandboxA, Alpha, pushLagBranch, "", "Push", pushLagFile, content, committed)
		}}
	}
	acts := []act{{dec2(4, 3, 38), func(w *story.World) {
		contentsPush(w, SandboxA, Alpha, pushLagBranch, "main", "Add the lag file", pushLagFile, "a\n", dec2(4, 3, 37))
	}}}
	acts = append(acts, openPR(SandboxA, Alpha, "Capture: push lag", pushLagBranch, 9, dec2(4, 3, 39))...)
	return append(acts,
		push(2, dec2(4, 3, 56), dec2(4, 3, 56)),
		push(3, dec2(4, 4, 17), dec2(4, 4, 17)),
		push(4, dec2(4, 4, 40), dec2(4, 4, 39)),
		act{dec2(4, 5, 1), func(w *story.World) { pr(w).Close() }},
		act{dec2(4, 5, 2), func(w *story.World) { pr(w).DeleteHeadBranch() }},
	)
}
