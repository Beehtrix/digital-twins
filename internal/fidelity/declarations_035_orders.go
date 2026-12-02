package fidelity

// Card 035 (pull request orders and the deep-page cap) removes these: the
// pr-orders capture's sandbox steps. Its cli/cli reads aren't replayed
// (Scenario.SkipPaths).

const causeOrders = "GraphQL orders the twin doesn't implement give no cursor for the next page"

func ordersDeclarations() []Declared {
	const orders = "the twin answers NOT_IMPLEMENTED for pullRequests(orderBy: {field: COMMENTS}) and for PullRequest.comments(orderBy:), so the first page gives no cursor for the second page's after to send (card 035)"
	return []Declared{
		{Cause: causeOrders, Reason: orders, Scenario: scPROrders, Steps: []int{37, 40, 55, 58, 73, 75}, Where: WhereRequest, Kind: DivUnbound},
	}
}
