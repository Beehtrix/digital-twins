package fidelity

// Card 044's divergences (the root capture), by root cause. Everything the
// capture settled about GET / is modelled; what is left is already a known
// cause, in this scenario's steps.

func rootDeclarations() []Declared {
	const (
		ct304   = "GitHub's cache keeps Content-Type on an anonymous 304; Go's net/http server deletes it from every 304, so the twin can't send it (docs/rate-limits.md)"
		budgets = "the lab's personas spend GitHub's budgets outside the capture (docs/rate-limits.md)"
	)
	return []Declared{
		{Cause: cause304Type, Reason: ct304, Scenario: scRoot, Steps: []int{6}, Where: "header content-type", Kind: DivMissing},
		{Cause: causeBudgets, Reason: budgets, Scenario: scRoot, Where: whereBudgets, Kind: DivValue},
	}
}
