package fidelity

// Card 030 (GraphQL validation errors in GitHub's shape) removes these: the
// validation capture, and the GraphQL errors in reads (graphQLDeclarations).

const causeValidation = "GraphQL validation errors are gqlgen's, not GitHub's"

func validationDeclarations() []Declared {
	const validation = "gqlgen parses and validates with graphql-js's rules and messages; GitHub has its own wording, a camelCase extensions.code with rule-specific fields, a path naming the operation, its own pagination messages, and REST-shaped 400s for a body that isn't a JSON object (card 030)"
	return []Declared{
		{Cause: causeValidation, Reason: validation, Scenario: scValidation, Where: "body.errors*|body.data"},
		// "variables not an object": GitHub answers a REST-shaped 400.
		{Cause: causeValidation, Reason: validation, Scenario: scValidation, Steps: []int{87}, Where: "status|body*|header x-github-media-type"},
	}
}
