package agreement

import (
	"strings"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// prEntities are the pull request domain's entities (docs/domain-pull-requests.md).
// Card 018 served them over GraphQL; card 019 serves them over REST. Until
// then each has its columns with both sides' names, its GraphQL read and no
// REST read (restPending), so the GraphQL side is checked alone: every column
// resolves, for every viewer, and a pull request is visible exactly when its
// repository is. Card 019 adds ops, rest, restOnly and the declared
// differences that table "Where REST and GraphQL disagree" lists.

func pulls(c cast) []string { return c.pulls }

// pullRoots is the GraphQL path to a pull request subject, "owner/name#n":
// its repository, and the pull request in it.
func pullRoots(s string) (root, inner string) {
	repo, number, _ := strings.Cut(s, "#")
	return gqlRepoRoot(repo), "pullRequest(number: " + number + ")"
}

// pullCols are a pull request's core fields (docs/domain-pull-requests.md,
// "Pull request"), with REST's single GET names.
var pullCols = []column{
	{name: "id", rest: "id", gql: "databaseId"},
	{name: "full_id", rest: "id", gql: "fullDatabaseId", gqlMap: toNumber},
	{name: "node_id", rest: "node_id", gql: "id"},
	{name: "number", rest: "number", gql: "number"},
	{name: "title", rest: "title", gql: "title"},
	{name: "body", rest: "body", gql: "body"},
	{name: "state", rest: "state", gql: "state", restMap: upper},
	{name: "closed", rest: "state", gql: "closed"},
	{name: "merged", rest: "merged", gql: "merged"},
	{name: "draft", rest: "draft", gql: "isDraft"},
	{name: "locked", rest: "locked", gql: "locked"},
	{name: "active_lock_reason", rest: "active_lock_reason", gql: "activeLockReason"},
	{name: "user", rest: "user.login", gql: "author.login"},
	{name: "author_association", rest: "author_association", gql: "authorAssociation"},
	{name: "created_at", rest: "created_at", gql: "createdAt"},
	{name: "updated_at", rest: "updated_at", gql: "updatedAt"},
	{name: "closed_at", rest: "closed_at", gql: "closedAt"},
	{name: "merged_at", rest: "merged_at", gql: "mergedAt"},
	{name: "head_ref", rest: "head.ref", gql: "headRefName"},
	{name: "head_sha", rest: "head.sha", gql: "headRefOid"},
	{name: "head_repo", rest: "head.repo.full_name", gql: "headRepository.nameWithOwner"},
	// REST says it only as head.repo.id differing from base.repo.id, which a
	// column can't, so it is compared on GraphQL's side alone.
	{name: "cross_repository", gql: "isCrossRepository"},
	{name: "base_ref", rest: "base.ref", gql: "baseRefName"},
	{name: "base_sha", rest: "base.sha", gql: "baseRefOid"},
	{name: "base_repo", rest: "base.repo.full_name", gql: "baseRepository.nameWithOwner"},
	{name: "repo", rest: "base.repo.full_name", gql: "repository.nameWithOwner"},
	{name: "merged_by", rest: "merged_by.login", gql: "mergedBy.login"},
	{name: "merge_commit_sha", rest: "merge_commit_sha", gql: "mergeCommit.oid"},
	{name: "mergeable", rest: "mergeable", gql: "mergeable"},
	{name: "milestone", rest: "milestone.number", gql: "milestone.number"},
	{name: "milestone_title", rest: "milestone.title", gql: "milestone.title"},
	{name: "additions", rest: "additions", gql: "additions"},
	{name: "deletions", rest: "deletions", gql: "deletions"},
	{name: "changed_files", rest: "changed_files", gql: "changedFiles"},
	{name: "commits", rest: "commits", gql: "commits.totalCount"},
	{name: "comments", rest: "comments", gql: "comments.totalCount"},
	{name: "html_url", rest: "html_url", gql: "url"},
	{name: "permalink", rest: "html_url", gql: "permalink"},
	{name: "path", rest: "html_url", gql: "resourcePath", restMap: webPath},
}

var labelCols = []column{
	{name: "node_id", rest: "node_id", gql: "id"},
	{name: "name", rest: "name", gql: "name"},
	{name: "color", rest: "color", gql: "color"},
	{name: "description", rest: "description", gql: "description"},
	{name: "default", rest: "default", gql: "isDefault"},
}

var fileCols = []column{
	{name: "filename", rest: "filename", gql: "path"},
	{name: "status", rest: "status", gql: "changeType", restMap: upper},
	{name: "additions", rest: "additions", gql: "additions"},
	{name: "deletions", rest: "deletions", gql: "deletions"},
}

var pullCommitCols = []column{
	{name: "sha", rest: "sha", gql: "commit.oid"},
	{name: "message", rest: "commit.message", gql: "commit.message"},
	{name: "author_name", rest: "commit.author.name", gql: "commit.author.name"},
	{name: "author_email", rest: "commit.author.email", gql: "commit.author.email"},
	{name: "author_date", rest: "commit.author.date", gql: "commit.author.date"},
	{name: "committer_name", rest: "commit.committer.name", gql: "commit.committer.name"},
	{name: "committer_date", rest: "commit.committer.date", gql: "commit.committer.date"},
	{name: "author", rest: "author.login", gql: "commit.author.user.login"},
	{name: "committer", rest: "committer.login", gql: "commit.committer.user.login"},
	{name: "parents", rest: "parents", gql: "commit.parents.totalCount"},
	{name: "html_url", rest: "html_url", gql: "commit.url"},
}

var issueCommentCols = []column{
	{name: "id", rest: "id", gql: "databaseId"},
	{name: "node_id", rest: "node_id", gql: "id"},
	{name: "body", rest: "body", gql: "body"},
	{name: "user", rest: "user.login", gql: "author.login"},
	{name: "author_association", rest: "author_association", gql: "authorAssociation"},
	{name: "created_at", rest: "created_at", gql: "createdAt"},
	{name: "updated_at", rest: "updated_at", gql: "updatedAt"},
	{name: "html_url", rest: "html_url", gql: "url"},
}

var reviewCols = []column{
	{name: "id", rest: "id", gql: "databaseId"},
	{name: "node_id", rest: "node_id", gql: "id"},
	{name: "state", rest: "state", gql: "state"},
	{name: "body", rest: "body", gql: "body"},
	{name: "user", rest: "user.login", gql: "author.login"},
	{name: "author_association", rest: "author_association", gql: "authorAssociation"},
	{name: "submitted_at", rest: "submitted_at", gql: "submittedAt"},
	{name: "commit_id", rest: "commit_id", gql: "commit.oid"},
	{name: "html_url", rest: "html_url", gql: "url"},
}

var reactionCols = []column{
	{name: "id", rest: "id", gql: "databaseId"},
	{name: "node_id", rest: "node_id", gql: "id"},
	{name: "content", rest: "content", gql: "content"},
	{name: "user", rest: "user.login", gql: "user.login"},
	{name: "created_at", rest: "created_at", gql: "createdAt"},
}

var assigneeCols = []column{
	{name: "id", rest: "id", gql: "databaseId"},
	{name: "login", rest: "login", gql: "login"},
}

// reviewRequestCols are what both sides say of a requested reviewer. A
// login needs an inline fragment on GraphQL's union, which a column's path
// can't say, so the reviewer's type stands in; the GraphQL tests check who.
var reviewRequestCols = []column{
	{name: "type", rest: "type", gql: "requestedReviewer.__typename"},
}

// pullChild is an entity for one of a pull request's connections.
func pullChild(name, field, nodeType string, cols []column) entity {
	return entity{
		name: name, nodeType: nodeType, gqlCovers: []string{"PullRequest." + field},
		columns: cols, subjects: pulls, restPending: "019",
		graphql: func(c *client, v world.Viewer, s string, _ variant) result {
			root, inner := pullRoots(s)
			return gqlManyIn(c, v, connection{root: root, field: field}, inner, cols)
		},
	}
}

func prEntities() []entity {
	return []entity{
		{
			name: "pull request", nodeType: "PullRequest", gqlCovers: []string{"Repository.pullRequest"},
			columns: pullCols, subjects: pulls, restPending: "019",
			graphql: func(c *client, v world.Viewer, s string, _ variant) result {
				root, inner := pullRoots(s)
				return gqlIn(c, v, root, inner, pullCols)
			},
		},
		{
			name: "repository pull requests", nodeType: "PullRequest", gqlCovers: []string{"Repository.pullRequests"},
			columns: pullCols, subjects: repos, restPending: "019",
			variants: []variant{
				{name: "default order"},
				{name: "open", rest: "state=open", gql: "states: [OPEN]"},
				{name: "closed", rest: "state=closed", gql: "states: [CLOSED, MERGED]"},
				{name: "created desc", rest: "sort=created&direction=desc", gql: "orderBy: {field: CREATED_AT, direction: DESC}"},
				{name: "updated asc", rest: "sort=updated&direction=asc", gql: "orderBy: {field: UPDATED_AT, direction: ASC}"},
				{name: "updated desc", rest: "sort=updated&direction=desc", gql: "orderBy: {field: UPDATED_AT, direction: DESC}"},
			},
			graphql: func(c *client, v world.Viewer, s string, vr variant) result {
				return gqlMany(c, v, connection{root: gqlRepoRoot(s), field: "pullRequests", args: vr.gql}, pullCols)
			},
		},
		pullChild("pull request labels", "labels", "Label", labelCols),
		pullChild("pull request files", "files", "PullRequestChangedFile", fileCols),
		pullChild("pull request commits", "commits", "PullRequestCommit", pullCommitCols),
		pullChild("pull request comments", "comments", "IssueComment", issueCommentCols),
		pullChild("pull request reviews", "reviews", "PullRequestReview", reviewCols),
		pullChild("pull request reactions", "reactions", "Reaction", reactionCols),
		pullChild("pull request assignees", "assignees", "User", assigneeCols),
		pullChild("pull request review requests", "reviewRequests", "ReviewRequest", reviewRequestCols),
	}
}
