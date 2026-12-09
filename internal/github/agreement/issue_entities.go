package agreement

import (
	"strings"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// Plain issues (card 092): REST's issues/get (card 089) against GraphQL's
// Repository.issue, for every plain issue the log has and a missing number,
// and an issue's labels the same way.

// missingIssue is a plain issue that doesn't exist: a number past the last.
const missingIssue = world.RepoAPI + "#999"

func issues(c cast) []string { return append(append([]string{}, c.issues...), missingIssue) }

// issueRoots is the GraphQL path to a plain issue subject, "owner/name#n".
func issueRoots(s string) (root, inner string) {
	repo, number, _ := strings.Cut(s, "#")
	return gqlRepoRoot(repo), "issue(number: " + number + ")"
}

// plainIssueCols are a plain issue's core fields, with REST's single GET
// names.
var plainIssueCols = []column{
	{name: "id", rest: "id", gql: "databaseId"},
	{name: "full_id", rest: "id", gql: "fullDatabaseId", gqlMap: toNumber},
	{name: "node_id", rest: "node_id", gql: "id"},
	{name: "number", rest: "number", gql: "number"},
	{name: "title", rest: "title", gql: "title"},
	{name: "body", rest: "body", gql: "body"},
	{name: "state", rest: "state", gql: "state", restMap: upper},
	{name: "state_reason", rest: "state_reason", gql: "stateReason", restMap: upper},
	{name: "closed", rest: "state", gql: "closed", restMap: isClosed},
	{name: "locked", rest: "locked", gql: "locked"},
	{name: "active_lock_reason", rest: "active_lock_reason", gql: "activeLockReason", restMap: lockReason},
	{name: "user", rest: "user.login", gql: "author.login"},
	{name: "author_association", rest: "author_association", gql: "authorAssociation"},
	{name: "created_at", rest: "created_at", gql: "createdAt"},
	{name: "updated_at", rest: "updated_at", gql: "updatedAt"},
	{name: "closed_at", rest: "closed_at", gql: "closedAt"},
	{name: "milestone", rest: "milestone.number", gql: "milestone.number"},
	{name: "milestone_title", rest: "milestone.title", gql: "milestone.title"},
	{name: "type", rest: "type.name", gql: "issueType.name"},
	{name: "type_id", rest: "type.node_id", gql: "issueType.id"},
	{name: "repo", rest: "repository_url", gql: "repository.nameWithOwner", restMap: repoOfURL},
	{name: "html_url", rest: "html_url", gql: "url"},
	{name: "path", rest: "html_url", gql: "resourcePath", restMap: webPath},
}

var plainIssueOnlyREST = []reasoned{
	{"url", "the API URL"},
	{"*_url", "API and web URLs GraphQL has no field for"},
	{"labels", "compared by the issue labels entity"},
	{"assignees", "assignees are card 096's on GraphQL"},
	{"assignee", "the first assignee, 2022-11-28 only; card 096's"},
	{"comments", "comments are card 094's on GraphQL"},
	{"reactions", "reactions are card 096's on GraphQL"},
	{"closed_by", "GraphQL has no closer on an Issue (its ClosedEvent, card 100, does)"},
	{"sub_issues_summary", "sub-issues are card 097's"},
	{"issue_dependencies_summary", "dependencies are card 097's"},
	{"timeline_url", "an API URL"},
	{"performed_via_github_app", "a documented constant: no App writes an issue (believed)"},
	{"pinned_comment", "comments are card 094's"},
	{"issue_field_values", "issue fields are not modelled"},
	{"status", "the organisation's planning status, derived (docs/domain-issues.md); GraphQL has it through projects, not modelled"},
}

// repoOfURL reads REST's repository_url as GraphQL's nameWithOwner.
func repoOfURL(v any, present bool) (any, bool) {
	s, ok := v.(string)
	if !present || !ok {
		return v, present
	}
	_, repo, found := strings.Cut(s, "/repos/")
	if !found {
		return v, true
	}
	return repo, true
}

// bodyNullIsEmptyIssue is bodyNullIsEmpty for a plain issue.
var bodyNullIsEmptyIssue = difference{
	reason: "A plain issue without a body has body null on REST and \"\" on GraphQL, whose body is non-null.",
	reconcile: func(_ situation, rest, gql *result) bool {
		return eachRow(rest, gql, func(r, g fact) bool {
			if v, ok := r["body"]; ok && v == nil && g["body"] == "" {
				r["body"] = ""
				return true
			}
			return false
		})
	},
}

func plainIssueEntities() []entity {
	labels := entity{
		name: "issue labels", ops: []string{"issues/get"}, nodeType: "Label", gqlCovers: []string{"Issue.labels"},
		columns: labelCols, subjects: issues,
		restOnly: []reasoned{
			{"id", "GraphQL's Label has no databaseId"}, {"url", "the API URL"},
			{"archived_at", "documented constant: nothing archives a label"},
			{"archived_by", "documented constant: nothing archives a label"},
		},
		rest: func(c *client, v world.Viewer, s string, _ variant) result {
			return restList(c, v, issueREST(s, ""), "labels", labelCols)
		},
		graphql: func(c *client, v world.Viewer, s string, _ variant) result {
			root, inner := issueRoots(s)
			return gqlManyIn(c, v, connection{root: root, field: "labels"}, inner, labelCols)
		},
	}
	return []entity{
		{
			name: "issue", ops: []string{"issues/get"}, nodeType: "Issue", gqlCovers: []string{"Repository.issue"},
			columns: plainIssueCols, restOnly: plainIssueOnlyREST, subjects: issues,
			rest: func(c *client, v world.Viewer, s string, _ variant) result {
				return restOne(c, v, issueREST(s, ""), plainIssueCols)
			},
			graphql: func(c *client, v world.Viewer, s string, _ variant) result {
				root, inner := issueRoots(s)
				return gqlIn(c, v, root, inner, plainIssueCols)
			},
			differences: []difference{bodyNullIsEmptyIssue},
		},
		labels,
	}
}
