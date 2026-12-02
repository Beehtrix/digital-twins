package fidelity

// Card 036 (outside collaborators, repository invitations and org reads)
// removes these: the org-reads capture.

const (
	causeCollabScopes = "GitHub's 404 for a read member's collaborators reads has an empty X-Accepted-OAuth-Scopes"
	causeUserRepos    = "GitHub's /users/{user}/repos?type=all lists repositories with a direct grant"
	causeBeforeCursor = "the normaliser takes /user/repos' before, a timestamp, for a cursor"
	causeSourcesScope = "GraphQL collaborators and permissionSources need admin:org"
)

func orgReadsDeclarations() []Declared {
	const (
		scopes  = "a member with read on a private repository gets 404 for collaborators, collaborators/{u} and its permission, as the twin answers, but GitHub's 404 carries X-Accepted-OAuth-Scopes with no value, which the twin leaves out (card 036)"
		repos   = "/users/ghtwin-alpha/repos?type=all and ghtwin-bravo's listed sandbox-a and sandbox-b, the public repositories they have a direct grant on, as type=member does; the twin lists only repositories they own (card 036)"
		before  = "the normaliser makes before= a cursor placeholder (it is one on the issues list), so the replay can't send /user/repos' timestamp; teach the normaliser to tell a timestamp from a cursor (card 036)"
		sources = "alpha's collaborators query (with permissionSources) was refused with INSUFFICIENT_SCOPES naming admin:org, one error per selection and no data; the twin refuses it as FORBIDDEN, per field with data (card 036: add it to fieldScopes)"
	)
	return []Declared{
		{Cause: causeCollabScopes, Reason: scopes, Scenario: scOrgReads, Steps: []int{11, 13, 18, 20, 68}, Where: "header x-accepted-oauth-scopes", Kind: DivMissing},
		{Cause: causeUserRepos, Reason: repos, Scenario: scOrgReads, Steps: []int{32, 36}, Where: WhereItems, Kind: DivMissing},
		{Cause: causeBeforeCursor, Reason: before, Scenario: scOrgReads, Steps: []int{42, 45}, Where: WhereRequest, Kind: DivUnbound},
		{Cause: causeSourcesScope, Reason: sources, Scenario: scOrgReads, Steps: []int{52, 53, 54}, Where: "body.errors*|body.data"},
	}
}
