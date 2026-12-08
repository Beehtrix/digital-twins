package fidelity

// What remains of the forks capture after card 037 (pull requests from
// forks): the lab tells #11 from the fork itself, so its head, the fork's
// branches and the deleted fork's null head.repo match.

func forksDeclarations() []Declared {
	const (
		etag = "header etag"
		weak = "GitHub sent a weak ETag for this list of pull requests (one of them from a fork); the twin's ETags are strong"
	)
	return []Declared{{Cause: causeWeakETag, Reason: weak, Scenario: scForks, Steps: []int{33}, Where: etag, Kind: DivFormat}}
}
