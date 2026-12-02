package graphql

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/prdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/graphql/model"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/prproj"
)

// Conversions from what the pull request reader returns to the models gqlgen
// serves, as convert.go does for the organisation domain: a converter sets
// exactly the fields in fields.txt, and the gate answers "not implemented"
// for the rest before the struct is looked at.

// actorModel is an author, merger or committer: a user, or an App's bot.
func actorModel(a orgproj.Account) model.Actor {
	if a.Kind == orgproj.KindBot {
		return botModel(a)
	}
	return userModel(a)
}

// userOnly is an account where GraphQL's type says User: a bot there is a
// bug in the twin's model (only users resolve a thread or react by user),
// and a bot's reaction has no User to show (believed), so it is null.
func userOnly(a orgproj.Account) *model.User {
	if a.Kind == orgproj.KindBot {
		return nil
	}
	return userModel(a)
}

func association(a prproj.Association) model.CommentAuthorAssociation {
	return model.CommentAuthorAssociation(a) // the same strings, a type of their own
}

func optionalTimestamp(t *time.Time) *string {
	if t == nil {
		return nil
	}
	return new(timestamp(*t))
}

// pullState maps a pull request's state to GraphQL's enum.
func pullState(s prdomain.State) (model.PullRequestState, error) {
	switch s {
	case prdomain.Open:
		return model.PullRequestStateOpen, nil
	case prdomain.Closed:
		return model.PullRequestStateClosed, nil
	case prdomain.Merged:
		return model.PullRequestStateMerged, nil
	}
	return "", fmt.Errorf("%w: pull request state %q", ErrUnexpected, s)
}

// lockReason maps the model's lower-case lock reason to GraphQL's enum.
func lockReason(r *string) (*model.LockReason, error) {
	if r == nil {
		return nil, nil //nolint:nilnil // not locked, or locked with no reason
	}
	m := map[string]model.LockReason{
		"off-topic": model.LockReasonOffTopic, "too heated": model.LockReasonTooHeated,
		"resolved": model.LockReasonResolved, "spam": model.LockReasonSpam,
	}
	reason, ok := m[*r]
	if !ok {
		return nil, fmt.Errorf("%w: lock reason %q", ErrUnexpected, *r)
	}
	return &reason, nil
}

// mergeable is GraphQL's mergeable. UNKNOWN is a state GitHub really has
// (docs/domain-pull-requests.md "Mergeability"), not a default for a missing
// value: the reader says whether it knows.
func mergeable(p prproj.Pull) model.MergeableState {
	known, ok := p.Mergeable()
	switch {
	case !known:
		return model.MergeableStateUnknown
	case ok:
		return model.MergeableStateMergeable
	}
	return model.MergeableStateConflicting
}

// mergeStateStatus is what the twin models of GitHub's merge state
// (captured in pr-bumps and review-decision, 2026-11-29): UNKNOWN while
// mergeable is (after a push, once merged); BLOCKED when the base's rule
// requires approvals and reviewDecision isn't APPROVED (REVIEW_REQUIRED or
// CHANGES_REQUESTED); CLEAN otherwise, a draft and a closed pull request
// included (a change request without a rule is CLEAN). believed, from the
// enum's description: DIRTY for a conflict. BEHIND, UNSTABLE, HAS_HOOKS and
// DRAFT need rules and checks the twin doesn't model, so it never says them.
func mergeStateStatus(p prproj.Pull) model.MergeStateStatus {
	switch mergeable(p) {
	case model.MergeableStateUnknown:
		return model.MergeStateStatusUnknown
	case model.MergeableStateConflicting:
		return model.MergeStateStatusDirty
	case model.MergeableStateMergeable:
	}
	if p.RequiresReview && p.Decision != prproj.DecisionApproved {
		return model.MergeStateStatusBlocked
	}
	return model.MergeStateStatusClean
}

// isCrossRepository is whether the head is in another repository than the
// base. The twin has no fork heads (backlog: pull-request-forks): a pull
// request's head is a branch of its base repository, so false is the true
// value for every pull request the model can produce. TestPullRequestConstants
// fails when an event gains a head repository, so whoever adds forks makes
// this read the projection, and headRepository with it.
func isCrossRepository(prproj.Pull) bool { return false }

// isDefaultLabel is whether GitHub made the label itself, one of the ten a new
// repository gets. The twin makes none (docs/domain-pull-requests.md "Labels
// and milestones": a label exists only through label_created, which has no
// such flag), so false is true for every label the model can produce.
func isDefaultLabel(prproj.Label) bool { return false }

// threadSubjectType is whether a thread is on a line or a whole file (card
// 034).
func threadSubjectType(t prproj.Thread) model.PullRequestReviewThreadSubjectType {
	if t.SubjectType == prdomain.OnFile {
		return model.PullRequestReviewThreadSubjectTypeFile
	}
	return model.PullRequestReviewThreadSubjectTypeLine
}

// isCollapsed is whether a thread shows collapsed: it equals isResolved, even
// for an outdated thread that isn't resolved (observed in 51 threads).
func isCollapsed(t prproj.Thread) bool { return t.IsResolved }

func pullModel(p prproj.Pull, viewerIsBot bool) (*model.PullRequest, error) {
	state, err := pullState(p.State)
	if err != nil {
		return nil, err
	}
	reason, err := lockReason(p.LockReason)
	if err != nil {
		return nil, err
	}
	repo, err := repoModel(p.Repository, viewerIsBot)
	if err != nil {
		return nil, err
	}
	m := &model.PullRequest{
		ID: p.NodeID(), DatabaseID: intp(p.ID), FullDatabaseID: new(strconv.FormatInt(p.ID, 10)), Number: p.Number,
		Title: p.Title, State: state, Closed: p.State != prdomain.Open, Merged: p.State == prdomain.Merged,
		IsDraft: p.IsDraft, Locked: p.Locked, ActiveLockReason: reason,
		Author: actorModel(p.Author), AuthorAssociation: association(p.AuthorAssociation),
		CreatedAt: timestamp(p.CreatedAt), UpdatedAt: timestamp(p.UpdatedAt),
		ClosedAt: optionalTimestamp(p.ClosedAt), MergedAt: optionalTimestamp(p.MergedAt),
		HeadRefName: p.HeadBranch, HeadRefOid: p.HeadSHA, BaseRefName: p.BaseBranch, BaseRefOid: p.BaseSHA,
		Repository: repo, BaseRepository: repo, HeadRepository: repo, IsCrossRepository: isCrossRepository(p),
		Mergeable: mergeable(p), MergeStateStatus: mergeStateStatus(p),
		LastEditedAt: optionalTimestamp(p.LastEditedAt), TotalCommentsCount: intp(int64(p.TotalComments)),
		Additions: p.Additions, Deletions: p.Deletions, ChangedFiles: p.ChangedFiles,
		URL: webURL + strings.TrimPrefix(p.WebPath(), "/"), ResourcePath: p.WebPath(), Permalink: webURL + strings.TrimPrefix(p.WebPath(), "/"),
	}
	if p.Body != nil {
		m.Body = *p.Body // GraphQL's body is non-null: empty for none
	}
	if p.MergedBy != nil {
		m.MergedBy = actorModel(*p.MergedBy)
	}
	if p.MergeCommit != nil {
		m.MergeCommit = commitModel(*p.MergeCommit)
	}
	if p.Milestone != nil {
		m.Milestone = milestoneModel(*p.Milestone)
	}
	return m, nil
}

func milestoneModel(ms prproj.Milestone) *model.Milestone {
	state, closed := model.MilestoneStateOpen, ms.Closed
	if closed {
		state = model.MilestoneStateClosed
	}
	path := fmt.Sprintf("/%s/milestone/%d", ms.Repo, ms.Number)
	return &model.Milestone{
		ID: ms.NodeID(), Number: ms.Number, Title: ms.Title, Description: ms.Description, State: state, Closed: closed,
		DueOn: optionalTimestamp(ms.DueOn), ClosedAt: optionalTimestamp(ms.ClosedAt),
		CreatedAt: timestamp(ms.CreatedAt), UpdatedAt: timestamp(ms.UpdatedAt), Creator: actorModel(ms.Creator),
		URL: webURL + strings.TrimPrefix(path, "/"), ResourcePath: path,
	}
}

func labelModel(l prproj.Label) *model.Label {
	path := fmt.Sprintf("/%s/labels/%s", l.Repo, url.PathEscape(l.Name))
	return &model.Label{
		ID: l.NodeID(), Name: l.Name, Color: l.Color, Description: l.Description, IsDefault: isDefaultLabel(l),
		CreatedAt: new(timestamp(l.CreatedAt)), UpdatedAt: new(timestamp(l.UpdatedAt)),
		URL: webURL + strings.TrimPrefix(path, "/"), ResourcePath: path,
	}
}

// changeType maps a file's status to GraphQL's enum: removed is DELETED here
// and "removed" on REST.
func changeType(status string) (model.PatchStatus, error) {
	switch status {
	case "added":
		return model.PatchStatusAdded, nil
	case "removed":
		return model.PatchStatusDeleted, nil
	case "modified":
		return model.PatchStatusModified, nil
	case "renamed":
		return model.PatchStatusRenamed, nil
	}
	return "", fmt.Errorf("%w: file status %q", ErrUnexpected, status)
}

func fileModel(f prproj.File) (*model.PullRequestChangedFile, error) {
	ct, err := changeType(f.Status)
	if err != nil {
		return nil, err
	}
	return &model.PullRequestChangedFile{Path: f.Path, ChangeType: ct, Additions: f.Additions, Deletions: f.Deletions}, nil
}

// headline is a commit message's first line, cut as GitHub cuts it: 69
// characters and an ellipsis when it has more than 70 (observed 2026-11-29 on
// cli/cli's merge commits: lines of 73 to 98 read as 70 with the ellipsis, and
// lines of 68 and exactly 70 whole).
func headline(message string) string {
	line, _, _ := strings.Cut(message, "\n")
	if utf8.RuneCountInString(line) <= 70 {
		return line
	}
	return string([]rune(line)[:69]) + "…"
}

func gitActor(g prproj.GitIdentity) *model.GitActor {
	a := &model.GitActor{Name: &g.Name, Email: &g.Email, Date: new(timestamp(g.At))}
	if g.User != nil {
		a.User = userOnly(*g.User)
	}
	return a
}

func commitModel(c prproj.Commit) *model.Commit {
	path := fmt.Sprintf("/%s/commit/%s", c.Repo, c.SHA)
	return &model.Commit{
		ID: c.NodeID(), Oid: c.SHA, AbbreviatedOid: c.SHA[:7], Message: c.Message, MessageHeadline: headline(c.Message),
		Author: gitActor(c.Author), Committer: gitActor(c.Committer),
		AuthoredDate: timestamp(c.Author.At), CommittedDate: timestamp(c.Committer.At),
		PushedDate: nil, // deprecated: GitHub answers null (captured)
		URL:        webURL + strings.TrimPrefix(path, "/"), ResourcePath: path,
	}
}

func pullCommitModel(c prproj.PullCommit) *model.PullRequestCommit {
	path := fmt.Sprintf("%s/commits/%s", c.WebPath(), c.Commit.SHA)
	return &model.PullRequestCommit{
		ID: c.NodeID(), Commit: commitModel(c.Commit), URL: webURL + strings.TrimPrefix(path, "/"), ResourcePath: path,
	}
}

func issueCommentModel(c prproj.IssueComment) *model.IssueComment {
	path := fmt.Sprintf("%s#issuecomment-%d", c.WebPath(), c.ID)
	return &model.IssueComment{
		ID: c.NodeID(), DatabaseID: intp(c.ID), Author: actorModel(c.Author), AuthorAssociation: association(c.AuthorAssociation),
		Body: c.Body, CreatedAt: timestamp(c.CreatedAt), UpdatedAt: timestamp(c.UpdatedAt),
		PublishedAt: new(timestamp(c.CreatedAt)), LastEditedAt: optionalTimestamp(c.LastEditedAt),
		URL: webURL + strings.TrimPrefix(path, "/"), ResourcePath: path,
	}
}

// reviewState maps the reader's state to GraphQL's enum.
func reviewState(s prproj.ReviewState) (model.PullRequestReviewState, error) {
	switch s {
	case prproj.ReviewApproved:
		return model.PullRequestReviewStateApproved, nil
	case prproj.ReviewChangesRequested:
		return model.PullRequestReviewStateChangesRequested, nil
	case prproj.ReviewCommented:
		return model.PullRequestReviewStateCommented, nil
	case prproj.ReviewDismissed:
		return model.PullRequestReviewStateDismissed, nil
	case prproj.ReviewPending:
		return model.PullRequestReviewStatePending, nil
	}
	return "", fmt.Errorf("%w: review state %q", ErrUnexpected, s)
}

// reviewStateOf is the reader's name for a state a client asks for.
func reviewStateOf(s model.PullRequestReviewState) prproj.ReviewState { return prproj.ReviewState(s) }

func reviewModel(rv prproj.Review) (*model.PullRequestReview, error) {
	state, err := reviewState(rv.State)
	if err != nil {
		return nil, err
	}
	path := fmt.Sprintf("%s#pullrequestreview-%d", rv.WebPath(), rv.ID)
	// publishedAt is the creation, pending or not (captured 2026-12-02: a
	// review started at 04:08:49 and submitted at 04:09:11 read 04:08:49).
	created := timestamp(rv.CreatedAt)
	return &model.PullRequestReview{
		ID: rv.NodeID(), DatabaseID: intp(rv.ID), Author: actorModel(rv.Author), AuthorAssociation: association(rv.AuthorAssociation),
		State: state, Body: rv.Body, SubmittedAt: optionalTimestamp(rv.SubmittedAt), CreatedAt: created, UpdatedAt: timestamp(rv.UpdatedAt), PublishedAt: &created,
		LastEditedAt: optionalTimestamp(rv.LastEditedAt),
		URL:          webURL + strings.TrimPrefix(path, "/"), ResourcePath: path,
	}, nil
}

func diffSide(s string) (model.DiffSide, error) {
	switch s {
	case "LEFT":
		return model.DiffSideLeft, nil
	case "RIGHT":
		return model.DiffSideRight, nil
	}
	return "", fmt.Errorf("%w: diff side %q", ErrUnexpected, s)
}

func threadModel(t prproj.Thread) (*model.PullRequestReviewThread, error) {
	side, err := diffSide(t.Side)
	if err != nil {
		return nil, err
	}
	m := &model.PullRequestReviewThread{
		ID: t.NodeID(), IsResolved: t.IsResolved, IsOutdated: t.IsOutdated, IsCollapsed: isCollapsed(t),
		Path: t.Path, OriginalLine: &t.Line, OriginalStartLine: t.StartLine, DiffSide: side,
		SubjectType: threadSubjectType(t), Line: t.CurrentLine,
	}
	// A one-line thread reports a start line equal to its line (observed: 30,
	// 30), and a range its own; both null when outdated. A range also names its
	// start side, which a one-line thread leaves null.
	if t.CurrentLine != nil {
		m.StartLine = t.CurrentStartLine
		if m.StartLine == nil {
			m.StartLine = t.CurrentLine
		}
	}
	if t.StartLine != nil {
		m.StartDiffSide = &side
	}
	if t.ResolvedBy != nil {
		if m.ResolvedBy = userOnly(*t.ResolvedBy); m.ResolvedBy == nil {
			return nil, fmt.Errorf("%w: thread %d resolved by a bot", ErrUnexpected, t.ID)
		}
	}
	return m, nil
}

// reviewCommentModel is a review comment. publishedAt is its review's
// submission, null while pending (captured 2026-12-02); a file-level comment
// has no line here (line and originalLine null, captured), though REST and the
// thread read 1.
func reviewCommentModel(c prproj.ReviewComment) *model.PullRequestReviewComment {
	path := fmt.Sprintf("%s#discussion_r%d", c.WebPath(), c.ID)
	m := &model.PullRequestReviewComment{
		ID: c.NodeID(), DatabaseID: intp(c.ID), Author: actorModel(c.Author), AuthorAssociation: association(c.AuthorAssociation),
		Body: c.Body, Path: c.Path, Line: c.Line, OriginalLine: &c.OriginalLine, StartLine: c.StartLine, OriginalStartLine: c.OriginalStartLine,
		Position: &c.Position, OriginalPosition: c.OriginalPosition, Outdated: c.Outdated, DiffHunk: c.DiffHunk,
		CreatedAt: timestamp(c.CreatedAt), UpdatedAt: timestamp(c.UpdatedAt),
		PublishedAt: optionalTimestamp(c.PublishedAt), LastEditedAt: optionalTimestamp(c.LastEditedAt),
		URL: webURL + strings.TrimPrefix(path, "/"), ResourcePath: path,
	}
	if c.SubjectType == prdomain.OnFile {
		m.Line, m.OriginalLine = nil, nil
	}
	return m
}

func reactionContent(c prdomain.Content) (model.ReactionContent, error) {
	m := map[prdomain.Content]model.ReactionContent{
		prdomain.ThumbsUp: model.ReactionContentThumbsUp, prdomain.ThumbsDown: model.ReactionContentThumbsDown,
		prdomain.Laugh: model.ReactionContentLaugh, prdomain.Hooray: model.ReactionContentHooray,
		prdomain.Confused: model.ReactionContentConfused, prdomain.Heart: model.ReactionContentHeart,
		prdomain.Rocket: model.ReactionContentRocket, prdomain.Eyes: model.ReactionContentEyes,
	}
	g, ok := m[c]
	if !ok {
		return "", fmt.Errorf("%w: reaction content %q", ErrUnexpected, c)
	}
	return g, nil
}

// reactionContentOf is the reader's content for a GraphQL one.
func reactionContentOf(c model.ReactionContent) (prdomain.Content, error) {
	for _, k := range prproj.ReactionContents() {
		if g, err := reactionContent(k); err == nil && g == c {
			return k, nil
		}
	}
	return "", fmt.Errorf("%w: reaction content %q", ErrUnexpected, c)
}

func reactionModel(r prproj.Reaction) (*model.Reaction, error) {
	content, err := reactionContent(r.Content)
	if err != nil {
		return nil, err
	}
	return &model.Reaction{
		ID: r.NodeID(), DatabaseID: intp(r.ID), Content: content, CreatedAt: timestamp(r.CreatedAt), User: userOnly(r.User),
	}, nil
}

func reactionGroupModels(groups []prproj.ReactionGroup) ([]*model.ReactionGroup, error) {
	out := make([]*model.ReactionGroup, len(groups))
	for i, g := range groups {
		content, err := reactionContent(g.Content)
		if err != nil {
			return nil, err
		}
		out[i] = &model.ReactionGroup{
			Content: content, CreatedAt: optionalTimestamp(g.CreatedAt),
			Users:    &model.ReactingUserConnection{TotalCount: g.Count},
			Reactors: &model.ReactorConnection{TotalCount: g.Count},
		}
	}
	return out, nil
}

func reviewRequestModel(q prproj.ReviewRequest) *model.ReviewRequest {
	rr := &model.ReviewRequest{ID: q.NodeID(), DatabaseID: intp(q.ID)}
	if q.Reviewer.Kind == orgproj.KindBot {
		rr.RequestedReviewer = botModel(q.Reviewer)
	} else {
		rr.RequestedReviewer = userModel(q.Reviewer)
	}
	return rr
}
