package fidelity

// Card 072's writes: repository create and delete, sent by the replay.

// causeAcceptedEmpty is GitHub leaving X-Accepted-OAuth-Scopes empty on one
// answer of an operation whose others name its scope.
const causeAcceptedEmpty = "GitHub's X-Accepted-OAuth-Scopes is sometimes empty"

func writeDeclarations() []Declared {
	const empty = "admin's two DELETE /repos a second apart answered X-Accepted-OAuth-Scopes delete_repo (new-repos 077, and forks 046) and then empty (new-repos 078), with the same token and nothing else different; no rule fits one answer, so the twin always names delete_repo"
	return []Declared{
		{Cause: causeAcceptedEmpty, Reason: empty, Scenario: scNewRepos, Steps: []int{78}, Where: "header x-accepted-oauth-scopes", Kind: DivValue},
	}
}
