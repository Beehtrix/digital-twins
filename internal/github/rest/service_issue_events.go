package rest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/rest/oas"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/prproj"
)

// An issue's events and timeline, and a repository's events (card 099,
// docs/domain-issues.md#events-and-the-timeline), over the events the
// projection writes for each cause. Captured in issues-rest, both versions
// (207 to 220 and 545 to 556), merge-ok and new-repos:
//
//   - an issue's events are oldest first, a repository's newest first, each
//     page with a Link header, over the repository's ID;
//   - a single event is 404 to an anonymous caller, though the repository is
//     public (209), and to anyone for an ID that isn't one (210);
//   - the timeline is the events and the issue's comments in the order they
//     happened, without the assigner of an assignment, and an anonymous
//     caller can read it (217);
//   - an issue that doesn't exist, or number 0, is 404 (215, 219, 220).
//
// The bodies are written past the encoder, as any JSON: the description's
// anyOf of some thirty event shapes has fields it lacks (docs/rest-codegen.md).
// Not implemented: an anonymous caller's lists of events (no capture), an
// App that can't read issues, the timeline of a pull request (its commits,
// reviews and line comments aren't served as items yet), a timeline of an
// issue that another's text refers to (a cross-referenced item), and a
// transferred event.

// eventsJSON writes a body past the encoder with the page's Link.
func (x *exchange) eventsJSON(body any, link string) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRepresentation, err)
	}
	x.text = &textBody{contentType: jsonContentType, body: string(raw), link: link}
	return errTextBody
}

// eventsReadable is what the lists of events need of the caller beyond
// reading the repository.
func (x *exchange) eventsReadable(ctx context.Context, v auth.Viewer, issue bool) error {
	if v == "" {
		return x.notImplemented("GitHub's answer to an anonymous caller's list of events (only a single event's 404 and the timeline were captured)")
	}
	if issue && plainIssuesHidden(ctx) {
		return x.fail(http.StatusForbidden, msgIntegration)
	}
	return nil
}

// IssuesListEvents is GET /repos/{owner}/{repo}/issues/{issue_number}/events:
// the issue's events, oldest first.
func (s *service) IssuesListEvents(ctx context.Context, params oas.IssuesListEventsParams) (oas.IssuesListEventsRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	is, err := s.issue(ctx, x, v, params.Owner, params.Repo, params.IssueNumber)
	if err != nil {
		return nil, err
	}
	if err := x.eventsReadable(ctx, v, !is.IsPull()); err != nil {
		return nil, err
	}
	pg, err := x.paginate(params.PerPage.Value, params.Page.Value)
	if err != nil {
		return nil, err
	}
	page, err := s.pulls.IssueEvents(ctx, v, is.ID, pg.args())
	if err != nil {
		return nil, fmt.Errorf("issue events: %w", err)
	}
	items := make([]*obj, len(page.Items))
	for i, ev := range page.Items {
		if items[i], err = s.eventObj(ctx, x, ev, false); err != nil {
			return nil, err
		}
	}
	path := fmt.Sprintf("/repositories/%d/issues/%d/events", is.RepoID, is.Number)
	return nil, x.eventsJSON(items, x.link(path, pg, page.Total))
}

// IssuesListEventsForRepo is GET /repos/{owner}/{repo}/issues/events: every
// issue's and pull request's events, newest first, each with its issue.
func (s *service) IssuesListEventsForRepo(ctx context.Context, params oas.IssuesListEventsForRepoParams) (oas.IssuesListEventsForRepoRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	r, err := s.repo(ctx, x, v, params.Owner, params.Repo)
	if err != nil {
		return nil, err
	}
	if err := x.eventsReadable(ctx, v, false); err != nil {
		return nil, err
	}
	if plainIssuesHidden(ctx) {
		return nil, x.notImplemented("an App without issues permission's list of a repository's events")
	}
	pg, err := x.paginate(params.PerPage.Value, params.Page.Value)
	if err != nil {
		return nil, err
	}
	page, err := s.pulls.RepoIssueEvents(ctx, v, r.FullName(), pg.args())
	if err != nil {
		return nil, fmt.Errorf("repository's issue events: %w", err)
	}
	items := make([]*obj, len(page.Items))
	issues := map[int64]*obj{}
	for i, ev := range page.Items {
		if items[i], err = s.eventWithIssue(ctx, x, v, ev, issues); err != nil {
			return nil, err
		}
	}
	path := fmt.Sprintf("/repositories/%d/issues/events", r.ID)
	return nil, x.eventsJSON(items, x.link(path, pg, page.Total))
}

// IssuesGetEvent is GET /repos/{owner}/{repo}/issues/events/{event_id}: one
// event with its issue, Last-Modified its time (believed: the captured one
// is also its issue's update time). An anonymous caller gets 404 (captured).
func (s *service) IssuesGetEvent(ctx context.Context, params oas.IssuesGetEventParams) (oas.IssuesGetEventRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	if _, err := s.repo(ctx, x, v, params.Owner, params.Repo); err != nil {
		return nil, err
	}
	if v == "" {
		return nil, x.notFound()
	}
	ev, err := s.pulls.IssueEventByID(ctx, v, params.Owner+"/"+params.Repo, int64(params.EventID))
	if errors.Is(err, prproj.ErrNotFound) {
		return nil, x.notFound()
	}
	if err != nil {
		return nil, fmt.Errorf("issue event: %w", err)
	}
	if !ev.Issue.IsPull() && plainIssuesHidden(ctx) {
		return nil, x.fail(http.StatusForbidden, msgIntegration)
	}
	o, err := s.eventWithIssue(ctx, x, v, ev, map[int64]*obj{})
	if err != nil {
		return nil, err
	}
	x.lastModified = ev.At
	return nil, x.eventsJSON(o, "")
}

// IssuesListEventsForTimeline is GET /repos/{owner}/{repo}/issues/{issue_number}/timeline:
// the issue's events and comments in the order they happened.
func (s *service) IssuesListEventsForTimeline(ctx context.Context, params oas.IssuesListEventsForTimelineParams) (oas.IssuesListEventsForTimelineRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	is, err := s.issue(ctx, x, v, params.Owner, params.Repo, params.IssueNumber)
	if err != nil {
		return nil, err
	}
	if !is.IsPull() && plainIssuesHidden(ctx) {
		return nil, x.fail(http.StatusForbidden, msgIntegration)
	}
	if is.IsPull() {
		return nil, x.notImplemented("the timeline of a pull request (its commits, reviews and line comments aren't served as items)")
	}
	pg, err := x.paginate(params.PerPage.Value, params.Page.Value)
	if err != nil {
		return nil, err
	}
	page, err := s.pulls.IssueTimeline(ctx, v, is.ID, pg.args())
	if err != nil {
		return nil, fmt.Errorf("timeline: %w", err)
	}
	items := make([]*obj, len(page.Items))
	for i, it := range page.Items {
		if items[i], err = s.timelineObj(ctx, x, v, it); err != nil {
			return nil, err
		}
	}
	path := fmt.Sprintf("/repositories/%d/issues/%d/timeline", is.RepoID, is.Number)
	return nil, x.eventsJSON(items, x.link(path, pg, page.Total))
}

// timelineObj is one item of a timeline: an event, or a comment as a
// "commented" item (its fields, with who wrote it as the actor).
func (s *service) timelineObj(ctx context.Context, x *exchange, v auth.Viewer, it prproj.TimelineItem) (*obj, error) {
	if it.Event != nil {
		return s.eventObj(ctx, x, *it.Event, true)
	}
	o, err := s.issueComment(ctx, x, v, *it.Comment)
	if err != nil {
		return nil, err
	}
	return o.set("actor", x.simpleUser(it.Comment.Author.Actor)).set("event", "commented"), nil
}
