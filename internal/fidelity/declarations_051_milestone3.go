package fidelity

// Card 051's captures (milestone 3: the git database). The twin serves git
// objects only as the commits of the pull request world it models, so every
// read of a blob, tree, tag, ref or commit the captures made in a throwaway
// repository, every write that made them, and the state a write left behind,
// diverges until the cards implementing milestone 3 land. Declared per
// scenario as one cause: the implementing cards narrow it by step as they go,
// and a stale line fails.

const causeM3 = "milestone 3 not implemented yet (card 051's captures; the implementing cards fix these)"

func milestone3Declarations() []Declared {
	const gitdb = "the twin has no git database writes, refs, tags or contents of a repository created in the capture (milestone 3); the throwaway repository's reads and writes differ from GitHub's"
	return []Declared{
		{Cause: causeM3, Reason: gitdb, Scenario: scGitREST},
	}
}
