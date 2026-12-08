package fidelity

import "strings"

// Card 049's captures (milestone 1: organisations and users). The twin serves
// most of what org-users reads; what is left is a known cause from another
// scenario, or one of the causes below. Declared by step, so a new bug
// elsewhere in the scenario still fails.

const (
	// GitHub's first organisations (and users) keep the node IDs of before
	// 2021 ("012:Organization81", base64), where the twin gives every account
	// a new-format one; and the normaliser, which replaces known database IDs
	// wherever they appear, found small ones inside those strings, so the
	// recorded value isn't even a template the twin could fill (card 065).
	causeLegacyAccountNode = "GitHub's oldest accounts keep legacy node IDs"
	// A path ID of 1 is also a database ID in the capture (mojombo is user 1),
	// so the replay binds it to that ID, which the lab doesn't tell yet. Query
	// parameters (per_page, page) are never bound (card 063).
	causeSmallNumber = "a small number in a capture's request path is also a database ID the lab doesn't tell, so the replay can't bind it"
	causeColumn      = "GitHub's GraphQL error column on a later line of a query counts from the start of the query"
)

func milestone1Declarations() []Declared {
	const (
		legacy  = "GET /organizations lists GitHub's first organisations, whose node IDs are the legacy format (MDEyOk9yZ2FuaXphdGlvbjgx is 012:Organization81); the twin gives the lab's telling of them new-format IDs, and the normaliser embedded small database IDs inside the recorded ones, so they can't match"
		small   = "/user/1, organization-roles/1, /user/keys/1 and /user/ssh_signing_keys/1 send 1 in the path, which is mojombo's database ID (GitHub's user 1): it binds once the lab tells GitHub's first users (card 067); a role or key 1 that doesn't exist is a 404 either way"
		flagged = "GitHub flagged ghtwin-charlie (docs/test-org.md): its profile 404s to everyone and its updated_at is later than the lab's; pendingMembers hides its invitation; its rate limits are lower"
		budgets = "the lab's personas spend GitHub's budgets outside the capture, so used, remaining and reset differ (docs/rate-limits.md)"
		weak    = "GitHub marks an ETag weak when it streams the body, which depends on its servers, not the resource (docs/rate-limits.md)"
		random  = "GET /zen's phrase, and GET /octocat's without s, is GitHub's random choice from its list; the twin draws from the same phrases with its seeded source, so the value can't match but the format is compared (docs/rest-codegen.md)"
		column  = "GitHub reported pendingMembers on line 5 at column 420 and collaborators on line 3 at 301 and 296: each is the field's 1-based offset from the start of the query, not of its line; but in the same responses requiresTwoFactorAuthentication on line 2 has its true column 3, and org-reads 052 to 054 give fields on line 3 their true columns, so no one rule fits every capture and the twin reports the column on the line (docs/graphql-organisation.md)"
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
	// The path IDs that are 1: GitHub's user 1 (mojombo), whom the lab
	// doesn't tell yet, and a role and keys numbered 1 that don't exist.
	smallSteps := []int{
		22, 54, 86, 118, 137, 193, 249, 305, 371, 374, 395, 398, 419, 422, 443, 446,
		623, 655, 687, 719, 738, 794, 850, 906, 972, 975, 996, 999, 1020, 1023, 1044, 1047,
	}
	orgLists := []int{132, 133, 188, 189, 244, 245, 300, 301, 600, 733, 734, 789, 790, 845, 846, 901, 902}
	return []Declared{
		{Cause: causeLegacyAccountNode, Reason: legacy, Scenario: o, Steps: orgLists, Where: "body[*].node_id", Kind: DivValue},
		{Cause: causeSmallNumber, Reason: small, Scenario: o, Steps: smallSteps, Where: WhereRequest, Kind: DivUnbound},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: []int{163, 219, 275, 331, 764, 820, 876, 932}},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: []int{429, 1030}, Where: "body.updated_at|header last-modified", Kind: DivOrder},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: []int{1205}, Where: "body.data.organization.pendingMembers.*"},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: []int{355, 956}, Where: strings.Join(limits, "|"), Kind: DivValue},
		{Cause: causeBudgets, Reason: budgets, Scenario: o, Steps: []int{187, 243, 299, 355, 788, 844, 900, 956}, Where: whereBudgets},
		{Cause: causeBudgets, Reason: budgets, Scenario: o, Steps: []int{1212, 1240, 1254}, Where: "body.data.rateLimit.*"},
		{Cause: causeWeakETag, Reason: weak, Scenario: o, Steps: []int{575, 581, 583, 590, 598, 600, 1176, 1182, 1184, 1191, 1199}, Where: whereETag, Kind: DivFormat},
		{Cause: causeGitHubRandom, Reason: random, Scenario: o, Steps: []int{184, 186, 240, 242, 296, 298, 352, 354, 599, 785, 787, 841, 843, 897, 899, 953, 955, 1200}, Where: "body", Kind: DivValue},
		{Cause: causeColumn, Reason: column, Scenario: o, Steps: []int{1219, 1224, 1233, 1238, 1247, 1250}, Where: "body.errors*.column", Kind: DivValue},
	}
}
