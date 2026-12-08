package fidelity

// Card 044's divergences (the root capture), by root cause. Everything the
// capture settled about GET / is modelled; what is left is already a known
// cause, in this scenario's steps.

func rootDeclarations() []Declared {
	const (
		weak    = "GitHub's anonymous GET / has a weak ETag (and so does a HEAD of it), and a weak tag sent back is a 304 there; the twin's are always strong, so the If-None-Match with GitHub's own weak tag (step 6) is a 200 on the twin (docs/rate-limits.md)"
		budgets = "the lab's personas spend GitHub's budgets outside the capture (docs/rate-limits.md)"
	)
	return []Declared{
		{Cause: causeWeakETag, Reason: weak, Scenario: scRoot, Steps: []int{3, 5, 7}, Where: whereETag, Kind: DivFormat},
		{Cause: causeWeakETag, Reason: weak, Scenario: scRoot, Steps: []int{6}, Where: "status|body|header etag"},
		{Cause: causeBudgets, Reason: budgets, Scenario: scRoot, Where: whereBudgets, Kind: DivValue},
	}
}
