package prdomain

import (
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/gitmodel"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
)

// Event types for the conversation on a pull request.
const (
	TypeIssueCommentPosted     eventlog.Type = "issue_comment_posted"
	TypeIssueCommentEdited     eventlog.Type = "issue_comment_edited"
	TypeIssueCommentDeleted    eventlog.Type = "issue_comment_deleted"
	TypeReviewSubmitted        eventlog.Type = "review_submitted"
	TypeReviewDismissed        eventlog.Type = "review_dismissed"
	TypeReviewEdited           eventlog.Type = "review_edited"
	TypeReviewThreadResolved   eventlog.Type = "review_thread_resolved"
	TypeReviewThreadUnresolved eventlog.Type = "review_thread_unresolved"
	TypeReviewCommentEdited    eventlog.Type = "review_comment_edited"
	TypeReviewCommentDeleted   eventlog.Type = "review_comment_deleted"
	TypeReactionAdded          eventlog.Type = "reaction_added"
	TypeReactionRemoved        eventlog.Type = "reaction_removed"
)

// IssueCommentPosted is someone who can see the repository commenting on a
// pull request's conversation, even a closed or merged one (observed). On a
// locked pull request only write can. The comment's database ID is the
// event's sequence.
type IssueCommentPosted struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	Body   string `json:"body"`
}

// EventType implements eventlog.Payload.
func (IssueCommentPosted) EventType() eventlog.Type { return TypeIssueCommentPosted }

func (p IssueCommentPosted) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	if err := a.canComment(pr, ev); err != nil {
		return err
	}
	if p.Body == "" {
		return fmt.Errorf("%w: a comment with no body", eventlog.ErrInvalid)
	}
	return nil
}

func (p IssueCommentPosted) apply(d *Domain, ev eventlog.Event) {
	d.state(p.Repo).prs[p.Number].issueCmts[ev.Seq] = &issueComment{author: ev.Actor}
}

// IssueCommentEdited is the comment's author, or an admin, changing its body.
type IssueCommentEdited struct {
	Repo    string `json:"repo"`
	Number  int    `json:"number"`
	Comment int64  `json:"comment"`
	Body    string `json:"body"`
}

// EventType implements eventlog.Payload.
func (IssueCommentEdited) EventType() eventlog.Type { return TypeIssueCommentEdited }

func (p IssueCommentEdited) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	c := pr.issueCmts[p.Comment]
	if c == nil {
		return fmt.Errorf("%w: comment %d on #%d", eventlog.ErrReference, p.Comment, p.Number)
	}
	if fold(c.author) != fold(ev.Actor) && !a.perm.AtLeast(orgdomain.Admin) {
		return fmt.Errorf("%w: %q didn't write comment %d and isn't an admin", eventlog.ErrNotAllowed, ev.Actor, p.Comment)
	}
	if p.Body == "" {
		return fmt.Errorf("%w: a comment with no body", eventlog.ErrInvalid)
	}
	return nil
}

func (IssueCommentEdited) apply(*Domain, eventlog.Event) {}

// IssueCommentDeleted is the comment's author, or someone with write,
// removing a comment.
type IssueCommentDeleted struct {
	Repo    string `json:"repo"`
	Number  int    `json:"number"`
	Comment int64  `json:"comment"`
}

// EventType implements eventlog.Payload.
func (IssueCommentDeleted) EventType() eventlog.Type { return TypeIssueCommentDeleted }

func (p IssueCommentDeleted) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	c := pr.issueCmts[p.Comment]
	if c == nil {
		return fmt.Errorf("%w: comment %d on #%d", eventlog.ErrReference, p.Comment, p.Number)
	}
	if fold(c.author) != fold(ev.Actor) && !a.perm.AtLeast(orgdomain.Write) {
		return fmt.Errorf("%w: %q didn't write comment %d and doesn't have write", eventlog.ErrNotAllowed, ev.Actor, p.Comment)
	}
	return nil
}

func (p IssueCommentDeleted) apply(d *Domain, _ eventlog.Event) {
	pr := d.state(p.Repo).prs[p.Number]
	delete(pr.issueCmts, p.Comment)
	for k := range pr.reactions { // a comment's reactions go with it
		if k.subject == OnIssueComment && k.id == p.Comment {
			delete(pr.reactions, k)
		}
	}
}

// InlineComment is one comment of a review: a new thread at a place in the
// diff, or a reply in an existing thread.
//
// A new thread names a Path and a Line (the last line of the range, on Side:
// RIGHT, the new file, unless it says LEFT), and optionally a StartLine for a
// range. The place must be in the pull request's diff, as GitHub requires
// ("Line could not be resolved"; believed). A reply names ReplyTo, the ID of
// a comment in the thread, and nothing about the place, which it inherits.
type InlineComment struct {
	Path      string `json:"path,omitempty"`
	Line      int    `json:"line,omitempty"`
	StartLine int    `json:"start_line,omitempty"`
	Side      Side   `json:"side,omitempty"`
	Body      string `json:"body"`
	ReplyTo   int64  `json:"reply_to,omitempty"`
}

// SideOrDefault is the comment's side: RIGHT unless it says otherwise.
func (c InlineComment) SideOrDefault() Side {
	if c.Side == "" {
		return Right
	}
	return c.Side
}

// ReviewSubmitted is someone who can see the repository submitting a review:
// a verdict, an optional body and the inline comments that go with it. It is
// also how a reply in a thread is made: GitHub makes it a one-comment
// COMMENTED review (observed). The review's database ID is the event's
// sequence, and its comments' are ids.Child(sequence, 1), (sequence, 2), ...;
// a new thread's ID is its first comment's.
//
// The pull request's author can't approve or request changes on it
// (believed: GitHub refuses it). A review on a closed or merged pull request
// is allowed (believed: no source forbids it). A review that says nothing (no
// body, no comments) is only valid as an approval.
type ReviewSubmitted struct {
	Repo     string          `json:"repo"`
	Number   int             `json:"number"`
	State    ReviewState     `json:"state"`
	Body     string          `json:"body,omitempty"`
	Comments []InlineComment `json:"comments,omitempty"`
}

// EventType implements eventlog.Payload.
func (ReviewSubmitted) EventType() eventlog.Type { return TypeReviewSubmitted }

func (p ReviewSubmitted) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	if err := a.canComment(pr, ev); err != nil {
		return err
	}
	if !p.State.valid() {
		return fmt.Errorf("%w: review state %q (want approved, changes_requested or commented)", eventlog.ErrInvalid, p.State)
	}
	if p.State != Commented && pr.isAuthor(ev.Actor) {
		return fmt.Errorf("%w: %q wrote #%d, so can't %s it", eventlog.ErrNotAllowed, ev.Actor, p.Number, map[ReviewState]string{Approved: "approve", ChangesRequested: "request changes on"}[p.State])
	}
	if p.State != Approved && p.Body == "" && len(p.Comments) == 0 {
		return fmt.Errorf("%w: a %s review needs a body or a comment", eventlog.ErrInvalid, p.State)
	}
	if len(p.Comments) >= ids.ChildrenPerSequence {
		return fmt.Errorf("%w: %d comments in one review (the most is %d)", eventlog.ErrInvalid, len(p.Comments), ids.ChildrenPerSequence-1)
	}
	var files []gitmodel.FileDiff
	if len(p.Comments) > 0 {
		files = d.diff(a.rs, pr)
	}
	for i, c := range p.Comments {
		if err := c.check(pr, files); err != nil {
			return fmt.Errorf("comment %d: %w", i+1, err)
		}
	}
	return nil
}

func (c InlineComment) check(pr *pull, files []gitmodel.FileDiff) error {
	if c.Body == "" {
		return fmt.Errorf("%w: a comment with no body", eventlog.ErrInvalid)
	}
	if c.ReplyTo != 0 {
		if pr.reviewCmts[c.ReplyTo] == nil {
			return fmt.Errorf("%w: reply to comment %d, which is not a review comment on #%d", eventlog.ErrReference, c.ReplyTo, pr.number)
		}
		if c.Path != "" || c.Line != 0 || c.StartLine != 0 || c.Side != "" {
			return fmt.Errorf("%w: a reply takes its place from the thread, so names no path, line or side", eventlog.ErrInvalid)
		}
		return nil
	}
	if c.Side != "" && c.Side != Left && c.Side != Right {
		return fmt.Errorf("%w: side %q (want LEFT or RIGHT)", eventlog.ErrInvalid, c.Side)
	}
	if c.Path == "" || c.Line < 1 {
		return fmt.Errorf("%w: a comment needs a path and a line from 1, or reply_to", eventlog.ErrInvalid)
	}
	if c.StartLine != 0 && (c.StartLine < 1 || c.StartLine >= c.Line) {
		return fmt.Errorf("%w: start line %d must be above 0 and before line %d", eventlog.ErrInvalid, c.StartLine, c.Line)
	}
	var f *gitmodel.FileDiff
	for i := range files {
		if files[i].Path == c.Path {
			f = &files[i]
		}
	}
	if f == nil {
		return fmt.Errorf("%w: %s is not in the diff of #%d", eventlog.ErrInvalid, c.Path, pr.number)
	}
	right := c.SideOrDefault() == Right
	for _, line := range []int{c.Line, c.StartLine} {
		if line != 0 && !f.Covers(line, right) {
			return fmt.Errorf("%w: line %d of %s (%s) is not part of the diff of #%d", eventlog.ErrInvalid, line, c.Path, c.SideOrDefault(), pr.number)
		}
	}
	return nil
}

func (p ReviewSubmitted) apply(d *Domain, ev eventlog.Event) {
	pr := d.state(p.Repo).prs[p.Number]
	pr.reviews[ev.Seq] = &review{author: ev.Actor, state: p.State, body: p.Body}
	for i, c := range p.Comments {
		id := ids.Child(ev.Seq, i+1)
		threadID := id
		if c.ReplyTo != 0 {
			threadID = pr.reviewCmts[c.ReplyTo].thread
		} else {
			pr.threads[id] = &thread{path: c.Path}
		}
		pr.reviewCmts[id] = &reviewComment{author: ev.Actor, thread: threadID, review: ev.Seq}
		pr.threads[threadID].comments = append(pr.threads[threadID].comments, id)
	}
}

// ReviewDismissed is someone with write dismissing an approval or a request
// for changes, with a message. A comment-only review can't be dismissed (as on
// GitHub). Approvals made stale by a push are dismissed without an event, when
// the review rule says so (CommitsPushed.apply marks them here, and the
// projection's reviews system there), so dismissing one again is refused.
type ReviewDismissed struct {
	Repo    string `json:"repo"`
	Number  int    `json:"number"`
	Review  int64  `json:"review"`
	Message string `json:"message"`
}

// EventType implements eventlog.Payload.
func (ReviewDismissed) EventType() eventlog.Type { return TypeReviewDismissed }

func (p ReviewDismissed) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Write)
	if err != nil {
		return err
	}
	r := pr.reviews[p.Review]
	switch {
	case r == nil:
		return fmt.Errorf("%w: review %d on #%d", eventlog.ErrReference, p.Review, p.Number)
	case r.state == Commented:
		return fmt.Errorf("%w: review %d only commented, and a comment review can't be dismissed", eventlog.ErrNotAllowed, p.Review)
	case r.dismissed:
		return fmt.Errorf("%w: review %d is already dismissed", eventlog.ErrInvalid, p.Review)
	case p.Message == "":
		return fmt.Errorf("%w: a dismissal needs a message", eventlog.ErrInvalid)
	}
	return nil
}

func (p ReviewDismissed) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].reviews[p.Review].dismissed = true
}

// ReviewEdited is a review's author changing its body (card 027), as REST's
// PUT /pulls/{n}/reviews/{id} does (captured 2026-11-29: the review's
// updatedAt and lastEditedAt become the edit's time, and the pull request's
// updatedAt moves late, as for a review). believed: a dismissed review can be
// edited too, and the body can't be emptied (the operation requires one).
type ReviewEdited struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	Review int64  `json:"review"`
	Body   string `json:"body"`
}

// EventType implements eventlog.Payload.
func (ReviewEdited) EventType() eventlog.Type { return TypeReviewEdited }

func (p ReviewEdited) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	r := pr.reviews[p.Review]
	switch {
	case r == nil:
		return fmt.Errorf("%w: review %d on #%d", eventlog.ErrReference, p.Review, p.Number)
	case fold(r.author) != fold(ev.Actor):
		return fmt.Errorf("%w: %q didn't write review %d", eventlog.ErrNotAllowed, ev.Actor, p.Review)
	case p.Body == "":
		return fmt.Errorf("%w: a review edit needs a body", eventlog.ErrInvalid)
	}
	return nil
}

func (p ReviewEdited) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].reviews[p.Review].body = p.Body
}

// threadAccess finds a thread for a resolve or unresolve.
func (d *Domain) threadAccess(ev eventlog.Event, repo string, number int, threadID int64) (*thread, error) {
	a, pr, err := d.pullAccess(ev, repo, number, orgdomain.Read)
	if err != nil {
		return nil, err
	}
	t := pr.threads[threadID]
	if t == nil {
		return nil, fmt.Errorf("%w: review thread %d on #%d", eventlog.ErrReference, threadID, number)
	}
	if err := a.authorOrWrite(pr, ev, "resolve its threads"); err != nil {
		return nil, err
	}
	return t, nil
}

// ReviewThreadResolved is the pull request's author, or someone with write
// (believed), resolving a thread. The thread's ID is its first comment's.
type ReviewThreadResolved struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	Thread int64  `json:"thread"`
}

// EventType implements eventlog.Payload.
func (ReviewThreadResolved) EventType() eventlog.Type { return TypeReviewThreadResolved }

func (p ReviewThreadResolved) check(d *Domain, ev eventlog.Event) error {
	t, err := d.threadAccess(ev, p.Repo, p.Number, p.Thread)
	if err != nil {
		return err
	}
	if t.resolved {
		return fmt.Errorf("%w: thread %d is already resolved", eventlog.ErrInvalid, p.Thread)
	}
	return nil
}

func (p ReviewThreadResolved) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].threads[p.Thread].resolved = true
}

// ReviewThreadUnresolved reopens a resolved thread, by the same people.
type ReviewThreadUnresolved struct {
	Repo   string `json:"repo"`
	Number int    `json:"number"`
	Thread int64  `json:"thread"`
}

// EventType implements eventlog.Payload.
func (ReviewThreadUnresolved) EventType() eventlog.Type { return TypeReviewThreadUnresolved }

func (p ReviewThreadUnresolved) check(d *Domain, ev eventlog.Event) error {
	t, err := d.threadAccess(ev, p.Repo, p.Number, p.Thread)
	if err != nil {
		return err
	}
	if !t.resolved {
		return fmt.Errorf("%w: thread %d is not resolved", eventlog.ErrInvalid, p.Thread)
	}
	return nil
}

func (p ReviewThreadUnresolved) apply(d *Domain, _ eventlog.Event) {
	d.state(p.Repo).prs[p.Number].threads[p.Thread].resolved = false
}

// ReviewCommentEdited is a review comment's author changing its body.
type ReviewCommentEdited struct {
	Repo    string `json:"repo"`
	Number  int    `json:"number"`
	Comment int64  `json:"comment"`
	Body    string `json:"body"`
}

// EventType implements eventlog.Payload.
func (ReviewCommentEdited) EventType() eventlog.Type { return TypeReviewCommentEdited }

func (p ReviewCommentEdited) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	c := pr.reviewCmts[p.Comment]
	if c == nil {
		return fmt.Errorf("%w: review comment %d on #%d", eventlog.ErrReference, p.Comment, p.Number)
	}
	if fold(c.author) != fold(ev.Actor) {
		return fmt.Errorf("%w: %q didn't write review comment %d", eventlog.ErrNotAllowed, ev.Actor, p.Comment)
	}
	if p.Body == "" {
		return fmt.Errorf("%w: a comment with no body", eventlog.ErrInvalid)
	}
	return nil
}

func (ReviewCommentEdited) apply(*Domain, eventlog.Event) {}

// ReviewCommentDeleted is a review comment's author, or someone with write,
// removing it. A thread that loses its last comment goes. believed: the
// first comment of a thread that still has replies can't be deleted, because
// what GitHub does with the replies isn't documented.
type ReviewCommentDeleted struct {
	Repo    string `json:"repo"`
	Number  int    `json:"number"`
	Comment int64  `json:"comment"`
}

// EventType implements eventlog.Payload.
func (ReviewCommentDeleted) EventType() eventlog.Type { return TypeReviewCommentDeleted }

func (p ReviewCommentDeleted) check(d *Domain, ev eventlog.Event) error {
	a, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	c := pr.reviewCmts[p.Comment]
	if c == nil {
		return fmt.Errorf("%w: review comment %d on #%d", eventlog.ErrReference, p.Comment, p.Number)
	}
	if fold(c.author) != fold(ev.Actor) && !a.perm.AtLeast(orgdomain.Write) {
		return fmt.Errorf("%w: %q didn't write review comment %d and doesn't have write", eventlog.ErrNotAllowed, ev.Actor, p.Comment)
	}
	if t := pr.threads[c.thread]; t.comments[0] == p.Comment && len(t.comments) > 1 {
		return fmt.Errorf("%w: comment %d starts a thread that has replies", eventlog.ErrNotAllowed, p.Comment)
	}
	return nil
}

func (p ReviewCommentDeleted) apply(d *Domain, _ eventlog.Event) {
	pr := d.state(p.Repo).prs[p.Number]
	c := pr.reviewCmts[p.Comment]
	t := pr.threads[c.thread]
	t.comments = removeID(t.comments, p.Comment)
	if len(t.comments) == 0 {
		delete(pr.threads, c.thread)
	}
	delete(pr.reviewCmts, p.Comment)
	for k := range pr.reactions {
		if k.subject == OnReviewComment && k.id == p.Comment {
			delete(pr.reactions, k)
		}
	}
	if r := pr.reviews[c.review]; r != nil && emptied(pr, c.review, r) {
		delete(pr.reviews, c.review)
		for k := range pr.reactions {
			if k.subject == OnReview && k.id == c.review {
				delete(pr.reactions, k)
			}
		}
	}
}

// emptied says whether a review has nothing left: a comment-only review with
// no body whose last comment is gone. GitHub deletes it with that comment
// (observed 2026-11-29: deleting a reply removes the reply's review from
// both APIs), and so does the projection.
func emptied(pr *pull, id int64, r *review) bool {
	if r.state != Commented || r.body != "" {
		return false
	}
	for _, c := range pr.reviewCmts {
		if c.review == id {
			return false
		}
	}
	return true
}

func removeID(ids []int64, id int64) []int64 {
	out := make([]int64, 0, len(ids))
	for _, x := range ids {
		if x != id {
			out = append(out, x)
		}
	}
	return out
}

// ReactionAdded is someone who can see the repository adding an emoji to a
// pull request, an issue comment, a review or a review comment. One reaction
// per actor, subject and content: adding it again is refused here (a REST
// write would answer 200 and change nothing). For a pull request, ID is
// unused. The reaction's database ID is the event's sequence.
type ReactionAdded struct {
	Repo    string  `json:"repo"`
	Number  int     `json:"number"`
	Subject Subject `json:"subject"`
	ID      int64   `json:"id,omitempty"`
	Content Content `json:"content"`
}

// EventType implements eventlog.Payload.
func (ReactionAdded) EventType() eventlog.Type { return TypeReactionAdded }

func (pr *pull) hasSubject(s Subject, id int64) bool {
	switch s {
	case OnPullRequest:
		return id == 0
	case OnIssueComment:
		return pr.issueCmts[id] != nil
	case OnReview:
		return pr.reviews[id] != nil
	case OnReviewComment:
		return pr.reviewCmts[id] != nil
	}
	return false
}

func checkReaction(pr *pull, s Subject, id int64, content Content) error {
	if !s.valid() {
		return fmt.Errorf("%w: reaction subject %q", eventlog.ErrInvalid, s)
	}
	if !content.valid() {
		return fmt.Errorf("%w: reaction %q (want +1, -1, laugh, hooray, confused, heart, rocket or eyes)", eventlog.ErrInvalid, content)
	}
	if !pr.hasSubject(s, id) {
		return fmt.Errorf("%w: %s %d on #%d", eventlog.ErrReference, s, id, pr.number)
	}
	return nil
}

func (p ReactionAdded) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	if err := checkReaction(pr, p.Subject, p.ID, p.Content); err != nil {
		return err
	}
	if pr.reactions[reactionKey{fold(ev.Actor), p.Subject, p.ID, p.Content}] {
		return fmt.Errorf("%w: %q already reacted %s", eventlog.ErrExists, ev.Actor, p.Content)
	}
	return nil
}

func (p ReactionAdded) apply(d *Domain, ev eventlog.Event) {
	d.state(p.Repo).prs[p.Number].reactions[reactionKey{fold(ev.Actor), p.Subject, p.ID, p.Content}] = true
}

// ReactionRemoved is an actor taking back their own reaction.
type ReactionRemoved struct {
	Repo    string  `json:"repo"`
	Number  int     `json:"number"`
	Subject Subject `json:"subject"`
	ID      int64   `json:"id,omitempty"`
	Content Content `json:"content"`
}

// EventType implements eventlog.Payload.
func (ReactionRemoved) EventType() eventlog.Type { return TypeReactionRemoved }

func (p ReactionRemoved) check(d *Domain, ev eventlog.Event) error {
	_, pr, err := d.pullAccess(ev, p.Repo, p.Number, orgdomain.Read)
	if err != nil {
		return err
	}
	if err := checkReaction(pr, p.Subject, p.ID, p.Content); err != nil {
		return err
	}
	if !pr.reactions[reactionKey{fold(ev.Actor), p.Subject, p.ID, p.Content}] {
		return fmt.Errorf("%w: %q has no %s reaction there", eventlog.ErrReference, ev.Actor, p.Content)
	}
	return nil
}

func (p ReactionRemoved) apply(d *Domain, ev eventlog.Event) {
	delete(d.state(p.Repo).prs[p.Number].reactions, reactionKey{fold(ev.Actor), p.Subject, p.ID, p.Content})
}
