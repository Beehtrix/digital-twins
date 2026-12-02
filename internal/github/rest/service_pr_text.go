package rest

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/gitmodel"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/prproj"
)

// A pull request's diff and patch: GET /repos/{o}/{r}/pulls/{n} with the
// diff or patch media type (docs/rest-pull-requests.md#media-types), which
// `gh pr diff` reads. They are git's own text for the same range as the
// pull request's files and commits (gitmodel's Diff and FormatPatch).

// GitHub refuses a pull request's diff past 300 files or 20,000 lines
// (believed: the 406 "Sorry, the diff exceeded the maximum number of files
// (300)" that gh users report, and its lines twin). Where exactly it cuts,
// what counts as a line and whether the patch has the same limits aren't
// recorded, so the twin answers 501 from those sizes on rather than guess.
const (
	maxDiffFiles = 300
	maxDiffLines = 20000
)

// pullText answers the pull request with its diff or patch, on the exchange
// for apiError to write.
func (s *service) pullText(ctx context.Context, x *exchange, v auth.Viewer, p prproj.Pull) error {
	g, err := s.pulls.PullGit(ctx, v, p.ID)
	if err != nil {
		return fmt.Errorf("pull request git: %w", err)
	}
	diff := g.Diff()
	if p.ChangedFiles >= maxDiffFiles || strings.Count(diff, "\n") >= maxDiffLines {
		return x.notImplemented("the " + x.media + " of a pull request of 300 files or 20,000 lines or more (GitHub refuses one past about that size)")
	}
	body := diff
	if x.media == mediaPatch {
		body, err = g.Patch()
		if errors.Is(err, gitmodel.ErrBinaryPatch) {
			// Observed on cli/cli: GitHub's patch carries the file as a GIT
			// binary patch, deflated by its zlib.
			return x.notImplemented("the patch of a commit that changes a binary file")
		}
		if err != nil {
			return err //nolint:wrapcheck // PullGit.Patch wraps its errors
		}
	}
	x.text = &textBody{param: x.media, body: body}
	return errTextBody
}
