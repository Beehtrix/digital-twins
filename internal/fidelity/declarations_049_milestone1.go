package fidelity

import "strings"

// Card 049's captures (milestone 1: organisations and users). The twin serves
// most of what org-users reads; what is left is a known cause from another
// scenario, or one of the causes below, which the cards implementing
// milestone 1 remove. Declared by step, so a new bug elsewhere in the
// scenario still fails.

const (
	causeM1 = "milestone 1 not implemented yet (card 049's captures; the implementing cards fix these)"
	// A capture script's own mistake, found by the replay: a small number in
	// a query (per_page=1, a role id of 1) is also a database ID somewhere in
	// the capture (mojombo is user 1), so the normaliser binds it to that ID.
	causeSmallNumber = "a small number in a capture's request is also a database ID, so the replay can't bind it"
	causeColumn      = "GitHub's GraphQL error column on a later line of a query counts from the start of the query"
)

func milestone1Declarations() []Declared {
	const (
		pending   = "GitHub lets a pending invitee read their own membership (200, state pending); the twin answers 403 to anyone who isn't a member of the organisation (docs/rest-organisation.md)"
		collab    = "GitHub answers a non-member's read of a public repository's collaborator (check, permission) with 403 (a push-access rule), where the twin says 404"
		scopes    = "the twin sends no X-Accepted-OAuth-Scopes on a 404 for a private repository's forks and invitations; GitHub sends it"
		anonRepos = "GitHub's anonymous repository lists carry permissions (all false but pull), which the twin leaves out"
		small     = "per_page=1, a role id of 1, /user/1 and /users?per_page=3 collide with the database IDs 1 to 3 of GitHub's first users; to re-capture with values that are no ID (docs/raw-captures.md#card-049-progress)"
		flagged   = "GitHub flagged ghtwin-charlie (docs/test-org.md): its profile 404s to everyone and its updated_at is later than the lab's; pendingMembers hides its invitation; its rate limits are lower"
		budgets   = "the lab's personas spend GitHub's budgets outside the capture, so used, remaining and reset differ (docs/rate-limits.md)"
		weak      = "GitHub marks an ETag weak when it streams the body, which depends on its servers, not the resource (docs/rate-limits.md)"
		edge      = "GitHub answers a 401 for a missing token, and anonymous GraphQL, from its edge, with its own headers (backlog: edge-error-headers)"
		invite    = "GitHub sends an invitation's created_at with milliseconds and a local offset (docs/rest-organisation.md)"
		specGap   = "an owner's GET /orgs/{org} has secret_scanning_validity_checks_enabled, which the pinned REST description doesn't (backlog: spec-gaps)"
		column    = "for a field on the fifth line GitHub reported column 420 (the offset of the field in the query's text from line 2), the twin the column on its line (backlog: graphql-error-columns)"
	)
	const o = scOrgUsers
	lowered := []string{
		"actions_runner_registration", "audit_log", "audit_log_streaming", "code_scanning_autofix", "code_search",
		"copilot_usage_records", "dependency_sbom", "dependency_snapshots", "enterprise_token_inventory", "scim", "search", "source_import",
	}
	limits := make([]string, 0, 2*len(lowered))
	for _, r := range lowered {
		limits = append(limits, "body.resources."+r+".limit", "body.resources."+r+".remaining")
	}
	smallSteps := []int{
		6, 22, 27, 38, 54, 59, 70, 86, 91, 102, 118, 123, 133, 134, 135, 137, 189, 190, 191, 193, 245, 246, 247, 249, 301, 302, 303, 305,
		371, 374, 379, 395, 398, 403, 419, 422, 427, 443, 446, 451, 600, 601, 607, 623, 628, 639, 655, 660, 671, 687, 692, 703, 719, 724,
		734, 735, 736, 738, 790, 791, 792, 794, 846, 847, 848, 850, 902, 903, 904, 906, 972, 975, 980, 996, 999, 1004, 1020, 1023, 1028,
		1044, 1047, 1052,
	}
	return []Declared{
		{Cause: causeM1, Reason: pending, Scenario: o, Steps: []int{110, 711}},
		{Cause: causeM1, Reason: collab, Scenario: o, Steps: []int{549, 550, 1150, 1151}},
		{Cause: causeM1, Reason: scopes, Scenario: o, Steps: []int{560, 567, 1161, 1168}, Where: "header x-accepted-oauth-scopes", Kind: DivMissing},
		{Cause: causeM1, Reason: anonRepos, Scenario: o, Steps: []int{581, 1182}, Where: "body[*].permissions", Kind: DivMissing},
		{Cause: causeSmallNumber, Reason: small, Scenario: o, Steps: smallSteps, Where: WhereRequest, Kind: DivUnbound},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: []int{163, 219, 275, 331, 764, 820, 876, 932}},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: []int{429, 1030}, Where: "body.updated_at|header last-modified", Kind: DivOrder},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: []int{1205}, Where: "body.data.organization.pendingMembers.*"},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: []int{355, 956}, Where: strings.Join(limits, "|"), Kind: DivValue},
		{Cause: causeBudgets, Reason: budgets, Scenario: o, Steps: []int{187, 243, 299, 355, 788, 844, 900, 956}, Where: whereBudgets},
		{Cause: causeBudgets, Reason: budgets, Scenario: o, Steps: []int{1212, 1240, 1254}, Where: "body.data.rateLimit.*"},
		{Cause: causeWeakETag, Reason: weak, Scenario: o, Steps: []int{575, 581, 583, 590, 1176, 1182, 1184, 1191}, Where: whereETag, Kind: DivFormat},
		{Cause: causeEdge, Reason: edge, Scenario: o, Steps: []int{579, 580, 587, 588, 591, 1180, 1181, 1188, 1189, 1192}, Where: "header access-control-expose-headers|header x-github-api-version-selected"},
		{Cause: causeEdge, Reason: edge, Scenario: o, Steps: []int{1281, 1282, 1283}, Where: whereAnyHdr},
		{Cause: causeInviteTime, Reason: invite, Scenario: o, Steps: []int{1, 15, 616}, Where: "body[*].created_at", Kind: DivFormat},
		{Cause: causeSpecGap, Reason: specGap, Scenario: o, Steps: []int{3, 604}, Where: whereValidityChecks, Kind: DivMissing},
		{Cause: causeColumn, Reason: column, Scenario: o, Steps: []int{1219, 1224, 1233, 1238, 1247, 1250}, Where: "body.errors*.column", Kind: DivValue},
	}
}
