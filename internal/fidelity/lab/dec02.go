package lab

import (
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/story"
)

// The chapters of the 2026-12-02 captures (card 029) are one file each, so
// the cards that model what they show (030 to 037) can change one without
// touching the others. Each leaves out, with a comment, the writes the twin
// has no event for; their effects are declared in internal/fidelity, in the
// file of the card that will model them.

// dec2 is a moment on 2026-12-02, the day of the nine captures.
func dec2(hour, minute, second int) time.Time {
	return time.Date(2026, time.December, 2, hour, minute, second, 0, time.UTC)
}

// contentsPush is a commit the contents API made: one file written, dated
// when GitHub made it (the response's commit date). The push is the act's
// time, the response's Date, as in the earlier chapters.
func contentsPush(w *story.World, repo, who, branch, from, message, path, content string, at time.Time) {
	b := w.Repo(repo).By(who).Branch(branch)
	if from != "" {
		b = b.From(from)
	}
	b.Push(story.Commit(message).File(path, content).AuthoredAt(at))
}

// openPR is a pull request opened at its created_at, with GitHub's
// background mergeability known mergeableAfter later (no conflict).
func openPR(repo, author, title, head string, number int, opened time.Time) []act {
	return []act{
		{opened, func(w *story.World) { w.Repo(repo).OpenPR(author, title).Head(head).Number() }},
		{opened.Add(mergeableAfter), func(w *story.World) { w.Repo(repo).PR(number).Mergeability(false) }},
	}
}
