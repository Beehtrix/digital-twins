package fidelity

// Card 042's divergences (the media-types capture), by root cause. Where
// GitHub's answer differs from the twin's only because of what the twin
// doesn't model, it's declared here; the rest were fixed.

const (
	causeCommitOffset = "commit dates carry a UTC offset on GitHub that the twin doesn't model"
	causeMalformed    = "a malformed path parameter is a 500 on the twin, a 404 on GitHub"
	causeVersionMedia = "GitHub's version error under a diff or patch Accept is the media layer's bare message"
)

func mediaTypesDeclarations() []Declared {
	const (
		offset    = "the commits of #8, #9 and sandbox-b #3 and #4 were made through the Git Data and contents APIs with a +11:00 offset in their dates, which a patch's Date lines (and the commits' SHAs) carry; the twin writes every commit date in UTC, so the patch differs on those lines only (backlog: commit-date-offsets)"
		malformed = "GET /pulls/abc is a 500 from ogen's parameter decoding where GitHub answers 404 (backlog: rest-malformed-path-params)"
		version   = "with a diff Accept, GitHub's 400 for an unsupported X-GitHub-Api-Version is {\"message\": <the text>} with no Bad Request, errors, documentation_url or status, and the text lists \"2026-03-10\" (most recent), and \"2022-11-28\" with a comma; without it (the reads capture) the body is the twin's. Only this one answer was captured (backlog: rest-media-type-extras)"
		clientID  = "GitHub keeps X-OAuth-Client-Id (twice) on a 304 of a diff; the twin never sends it on a 304 (docs/server.md)"
		weak      = "GitHub marks the ETag of a pull request list weak when it streams the body, which depends on its servers (docs/rate-limits.md)"
		budgets   = "the lab's personas spend GitHub's budgets outside the capture (docs/rate-limits.md)"
		edge      = "GitHub answers bad credentials from its edge, with another Access-Control-Expose-Headers list (backlog: edge-error-headers)"
	)
	return []Declared{
		{Cause: causeCommitOffset, Reason: offset, Scenario: scMediaTypes, Steps: []int{9, 13, 17, 21}, Where: "body", Kind: DivValue},
		{Cause: causeMalformed, Reason: malformed, Scenario: scMediaTypes, Steps: []int{41}},
		{Cause: causeVersionMedia, Reason: version, Scenario: scMediaTypes, Steps: []int{44}},
		{Cause: causeClientID, Reason: clientID, Scenario: scMediaTypes, Steps: []int{33, 34}, Where: whereClientID, Kind: DivMissing},
		{Cause: causeWeakETag, Reason: weak, Scenario: scMediaTypes, Steps: []int{62}, Where: whereETag, Kind: DivFormat},
		{Cause: causeBudgets, Reason: budgets, Scenario: scMediaTypes, Steps: []int{63}, Where: "body.rate.*|body.resources.*", Kind: DivValue},
		{Cause: causeEdge, Reason: edge, Scenario: scMediaTypes, Steps: []int{43}, Where: "header access-control-expose-headers", Kind: DivValue},
	}
}
