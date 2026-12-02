package rest

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/prdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/rest/oas"
	"github.com/jay-aye-see-kay/digital-twins/internal/ids"
	"github.com/jay-aye-see-kay/digital-twins/internal/msgpack"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/prproj"
)

// Pull requests read through REST's issues endpoints (card 026,
// docs/rest-pull-requests.md#issues). Every issue the twin has is a pull
// request, so the issue list is the pull requests, each as GitHub's issue
// with its pull_request object; a number that isn't a pull request is a 404,
// as a missing issue is. Observed 2026-12-01 (captures/…-issues) on a
// repository whose issues were all pull requests.

// The issue list's documentation URLs: GitHub's old one on its validation
// failures, the current one on the since error (observed).
const (
	issuesValidationDocs = "https://docs.github.com/v3/issues/#list-issues"
	issuesListDocs       = "https://docs.github.com/rest/issues/issues#list-repository-issues"
	errIssuesSince       = "The since parameter needs to be in ISO 8601 format: YYYY-MM-DDTHH:MM:SSZ"
)

// The issue list's cursor parameters.
const (
	paramAfter  = "after"
	paramBefore = "before"
)

// errIssueCursor is an after or before the twin didn't give.
var errIssueCursor = errors.New("not an issue list cursor")

// IssuesGet is GET /repos/{owner}/{repo}/issues/{issue_number}: a pull
// request as an issue, with Last-Modified its updated_at (observed).
func (s *service) IssuesGet(ctx context.Context, params oas.IssuesGetParams) (oas.IssuesGetRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	p, err := s.pull(ctx, x, v, params.Owner, params.Repo, params.IssueNumber)
	if err != nil {
		return nil, err
	}
	o, err := s.issueObj(ctx, x, v, p)
	if err != nil {
		return nil, err
	}
	x.lastModified = p.UpdatedAt
	var out oas.Issue
	if err := decodeInto(o, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// IssuesListForRepo is GET /repos/{owner}/{repo}/issues. Observed 2026-12-01:
//
//   - state is open (the default), closed (closed and merged) or all, and
//     anything else is a 422;
//   - sort is created (the default), updated or comments (by
//     totalCommentsCount), and anything else is created; direction is asc,
//     and anything else is descending;
//   - since keeps those updated at or after it, and a value that isn't a
//     time is a 422;
//   - creator and assignee are logins (an unknown one keeps none), assignee
//     also none or *; milestone is none, * or a number, and a number with no
//     milestone is a 422; labels is a comma-separated list of names, all of
//     which an issue must have (GitHub's documented rule);
//   - pages are numbered, and the Link header carries keyset cursors
//     (after and before) as well: see issueLink.
//
// mentioned, type and issue_field_values aren't implemented: the twin
// models no mentions, issue types or issue fields.
func (s *service) IssuesListForRepo(ctx context.Context, params oas.IssuesListForRepoParams) (oas.IssuesListForRepoRes, error) {
	x, v := exchangeFrom(ctx), auth.ViewerFrom(ctx)
	r, err := s.repo(ctx, x, v, params.Owner, params.Repo)
	if err != nil {
		return nil, err
	}
	for name, set := range map[string]bool{"mentioned": params.Mentioned.Set, "type": params.Type.Set, "issue_field_values": params.IssueFieldValues.Set} {
		if set {
			return nil, x.notImplemented(name)
		}
	}
	q, err := s.issueQuery(ctx, x, v, r.FullName(), params)
	if err != nil {
		return nil, err
	}
	pg, err := x.paginate(params.PerPage.Value, params.Page.Value)
	if err != nil {
		return nil, err
	}
	if q.Page, err = issuePage(x, pg, q.Sort); err != nil {
		return nil, err
	}
	page, err := s.pulls.Pulls(ctx, v, r.FullName(), q)
	if err != nil {
		return nil, fmt.Errorf("issues: %w", err)
	}
	objs := make([]*obj, len(page.Items))
	for i, p := range page.Items {
		if objs[i], err = s.issueObj(ctx, x, v, p); err != nil {
			return nil, err
		}
	}
	items, err := decodeAll[oas.Issue](objs)
	if err != nil {
		return nil, err
	}
	link, err := x.issueLink(fmt.Sprintf("/repositories/%d/issues", r.ID), pg, q.Sort, page)
	if err != nil {
		return nil, err
	}
	return &oas.IssuesListForRepoOKHeaders{Link: optLink(link), Response: items}, nil
}

// issueQuery reads the list's filters and order.
func (s *service) issueQuery(ctx context.Context, x *exchange, v auth.Viewer, repo string, params oas.IssuesListForRepoParams) (prproj.PullQuery, error) {
	var q prproj.PullQuery
	switch params.State.Value {
	case "", stateOpen:
		q.States = []prdomain.State{prdomain.Open}
	case stateClosed:
		q.States = []prdomain.State{prdomain.Closed, prdomain.Merged}
	case wordAll:
	default:
		return q, x.invalidParam("Issue", "state", params.State.Value, issuesValidationDocs)
	}
	switch params.Sort.Value {
	case sortUpdated:
		q.Sort = prproj.SortUpdated
	case "comments":
		q.Sort = prproj.SortComments
	default:
		q.Sort = prproj.SortCreated
	}
	q.Descending = desc(params.Direction.Value, true)
	if since := params.Since.Value; since != "" {
		var c prproj.CommentQuery
		if err := x.since(since, &c); err != nil {
			return q, x.failDocs(x.problem.status, errIssuesSince, issuesListDocs)
		}
		q.Since = c.Since
	}
	q.Creator = params.Creator.Value
	q.Assignee = params.Assignee.Value
	if m := params.Milestone.Value; m != "" && m != prproj.FilterNone && m != prproj.FilterAny {
		n, ok := wholeNumber(m)
		if !ok {
			return q, x.invalidParam("Issue", "milestone", m, issuesValidationDocs)
		}
		found, err := s.pulls.HasMilestone(ctx, v, repo, n)
		if err != nil {
			return q, fmt.Errorf("milestone: %w", err)
		}
		if !found {
			return q, x.invalidParam("Issue", "milestone", m, issuesValidationDocs)
		}
		m = strconv.FormatInt(n, 10)
		q.Milestone = m
	} else {
		q.Milestone = m
	}
	if params.Labels.Set && params.Labels.Value != "" {
		for l := range strings.SplitSeq(params.Labels.Value, ",") {
			if l = strings.TrimSpace(l); l != "" {
				q.AllLabels = append(q.AllLabels, l)
			}
		}
	}
	return q, nil
}

// issuePage is the window: a keyset one when the request has an after or
// before cursor (from a Link), else the numbered page.
func issuePage(x *exchange, pg pagination, sort prproj.PullSort) (projection.PageArgs, error) {
	vals, err := url.ParseQuery(x.rawQuery)
	if err != nil {
		vals = url.Values{}
	}
	args := projection.PageArgs{Size: int(pg.perPage)}
	switch {
	case vals.Get(paramAfter) != "":
		args.After, err = fromIssueCursor(vals.Get(paramAfter), sort)
	case vals.Get(paramBefore) != "":
		args.Before, err = fromIssueCursor(vals.Get(paramBefore), sort)
		args.Backward = true
	default:
		return pg.args(), nil
	}
	if err != nil {
		return args, x.notImplemented(fmt.Sprintf("a cursor the twin didn't give (%v)", err))
	}
	return args, nil
}

// issueLink is the issue list's Link header (observed 2026-12-01): next with
// the page's last cursor as after, then prev with its first as before, each
// only when rows lie that way, and no first or last. Each carries the
// request's query with the cursor set (replacing one sent, or appended), the
// other cursor dropped, and page moved by one (in place, or appended).
func (x *exchange) issueLink(path string, pg pagination, sort prproj.PullSort, page projection.Paged[prproj.Pull]) (string, error) {
	n := len(page.Cursors)
	if n == 0 {
		return "", nil
	}
	var rels []string
	add := func(rel, set, drop, cursor string, p int64) error {
		c, err := toIssueCursor(cursor, sort)
		if err != nil {
			return err
		}
		q := x.queryWith([][2]string{{set, c}, {"page", strconv.FormatInt(max(1, p), 10)}}, drop)
		rels = append(rels, fmt.Sprintf("<%s>; rel=%q", x.api+path+"?"+q, rel))
		return nil
	}
	if page.HasNext {
		if err := add("next", paramAfter, paramBefore, page.Cursors[n-1], pg.page+1); err != nil {
			return "", err
		}
	}
	if page.HasPrevious {
		if err := add("prev", paramBefore, paramAfter, page.Cursors[0], pg.page-1); err != nil {
			return "", err
		}
	}
	return strings.Join(rels, ", "), nil
}

// issueCursorPrefix starts GitHub's REST issue cursor: standard base64 of
// "cursor:v2:" and the MessagePack array [key, issue ID], where the key is
// the sort's value, a time in milliseconds or a comment count, as an
// unsigned integer (observed 2026-12-01). The twin's is the same, with its
// own values, so a consumer that follows the Link reads the page after.
const issueCursorPrefix = "cursor:v2:"

// toIssueCursor turns a projection cursor (key, pull request ID) into
// GitHub's issue cursor (key as a number, issue ID).
func toIssueCursor(s string, sort prproj.PullSort) (string, error) {
	c, err := projection.DecodeCursor(s)
	if err != nil {
		return "", fmt.Errorf("%w: %w", errIssueCursor, err)
	}
	var k uint64
	if sort == prproj.SortComments {
		n, err := strconv.ParseUint(c.Key, 10, 64)
		if err != nil {
			return "", fmt.Errorf("%w: %q", errIssueCursor, c.Key)
		}
		k = n
	} else {
		t, err := projection.ParseTime(c.Key)
		if err != nil {
			return "", fmt.Errorf("%w: %w", errIssueCursor, err)
		}
		k = uint64(t.UnixMilli())
	}
	buf := append([]byte(issueCursorPrefix), msgpack.Array2)
	buf = msgpack.AppendUint(buf, k)
	buf = msgpack.AppendUint(buf, uint64(ids.Child(c.ID, 1))) //nolint:gosec // database IDs are positive sequence numbers
	return base64.StdEncoding.EncodeToString(buf), nil
}

// fromIssueCursor reads what toIssueCursor made back into the projection's.
func fromIssueCursor(s string, sort prproj.PullSort) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil || !strings.HasPrefix(string(raw), issueCursorPrefix) || len(raw) <= len(issueCursorPrefix) {
		return "", fmt.Errorf("%w: %q", errIssueCursor, s)
	}
	body := raw[len(issueCursorPrefix):]
	if body[0] != msgpack.Array2 {
		return "", fmt.Errorf("%w: %q", errIssueCursor, s)
	}
	k, rest, err := msgpack.ReadUint(body[1:])
	if err != nil {
		return "", fmt.Errorf("%w: %w", errIssueCursor, err)
	}
	issueID, rest, err := msgpack.ReadUint(rest)
	if err != nil || len(rest) != 0 || issueID%ids.ChildrenPerSequence != 1 {
		return "", fmt.Errorf("%w: %q", errIssueCursor, s)
	}
	c := projection.Cursor{HasKey: true, ID: int64(issueID / ids.ChildrenPerSequence)} //nolint:gosec // decoded from a twin ID
	if sort == prproj.SortComments {
		c.Key = fmt.Sprintf("%010d", k)
	} else {
		c.Key = projection.FormatTime(time.UnixMilli(int64(k))) //nolint:gosec // a time the twin encoded
	}
	return c.Encode(), nil
}

// issueObj is a pull request as GitHub's issue. Its id is the issue facet's
// (ids.Child(seq, 1): docs/pull-request-events.md), its node_id the pull
// request's (observed: a PR_ node ID), and its fields the pull request's,
// with the issue's own URLs and the pull_request object.
func (s *service) issueObj(ctx context.Context, x *exchange, v auth.Viewer, p prproj.Pull) (*obj, error) {
	u := x.pullURLs(p.PullRef)
	labels, err := s.labels(ctx, x, v, p)
	if err != nil {
		return nil, err
	}
	users, _, err := s.people(ctx, x, v, p)
	if err != nil {
		return nil, err
	}
	reactions, err := s.reactions(ctx, v, p.ID, prdomain.OnPullRequest, 0, u.issue)
	if err != nil {
		return nil, err
	}
	var closedBy any
	if p.ClosedBy != nil {
		closedBy = x.simpleUser(p.ClosedBy.Actor)
	}
	o := newObj().
		set("id", ids.Child(p.ID, 1)).set("node_id", p.NodeID()).set("url", u.issue).set("repository_url", u.repo).
		set("labels_url", u.issue+"/labels{/name}").set("comments_url", u.issue+"/comments").
		set("events_url", u.issue+"/events").set("html_url", webOf(p.PullRef)).set("number", p.Number).
		set("state", restState(p.State)).set("state_reason", stateReason(p)).set("title", p.Title).
		set("body", optString(p.Body)).set("user", x.simpleUser(p.Author.Actor)).set("labels", labels)
	if x.version == Version20221128 {
		var first any
		if len(users) > 0 {
			first = users[0]
		}
		o.set("assignee", first)
	}
	var milestone any
	if p.Milestone != nil {
		milestone = x.milestone(*p.Milestone)
	}
	return o.set("assignees", users).set("milestone", milestone).set("locked", p.Locked).
		set("active_lock_reason", optString(p.LockReason)).set("comments", p.Comments).
		set("pull_request", newObj().set("url", u.self).set("html_url", webOf(p.PullRef)).
			set("diff_url", webOf(p.PullRef)+".diff").set("patch_url", webOf(p.PullRef)+".patch").
			set("merged_at", optTimestamp(p.MergedAt))).
		set("closed_at", optTimestamp(p.ClosedAt)).set("created_at", timestamp(p.CreatedAt)).
		set("updated_at", timestamp(p.UpdatedAt)).set("draft", p.IsDraft).set("closed_by", closedBy).
		set("timeline_url", u.issue+"/timeline").set("type", issueType(p)).
		set("performed_via_github_app", issuePerformedViaApp(p)).
		set("author_association", string(p.AuthorAssociation)).set("reactions", reactions).
		set("issue_field_values", issueFieldValues(p)), nil
}
