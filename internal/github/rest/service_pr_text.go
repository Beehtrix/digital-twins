package rest

import (
	"context"
	"errors"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/gitmodel"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/prproj"
)

// A pull request's diff and patch: GET /repos/{o}/{r}/pulls/{n} with the
// diff or patch media type (docs/rest-pull-requests.md#media-types), which
// `gh pr diff` reads. They are git's own text for the same range as the
// pull request's files and commits (gitmodel's Diff and FormatPatch).

// GitHub refuses a pull request's diff past 300 files (believed: the 406
// "Sorry, the diff exceeded the maximum number of files (300)" that gh users
// report; not recorded, the largest lab pull request has 27 files). It does
// not refuse one for its lines: the lab's diff-lines pull request, 17 files
// and 66,598 lines of diff, was served whole (card 042). Where exactly the
// file cut is and whether the patch has the same limit aren't recorded, so
// the twin answers 501 from 300 files on rather than guess.
const maxDiffFiles = 300

// pullText answers the pull request with its diff or patch, on the exchange
// for apiError to write.
func (s *service) pullText(ctx context.Context, x *exchange, v auth.Viewer, p prproj.Pull) error {
	g, err := s.pulls.PullGit(ctx, v, p.ID)
	if err != nil {
		return fmt.Errorf("pull request git: %w", err)
	}
	diff := g.Diff()
	if p.ChangedFiles >= maxDiffFiles {
		return x.notImplemented("the " + x.media + " of a pull request of 300 files or more (GitHub refuses one past about that size)")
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
	// As GitHub sends it (observed on cli/cli's pull requests, 2026-12-02,
	// and the test org, card 042): the Accept's own media ranges, in UTF-8.
	x.text = &textBody{contentType: x.mediaType + "; charset=utf-8", body: body}
	return errTextBody
}
