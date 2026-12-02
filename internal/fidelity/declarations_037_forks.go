package fidelity

// What remains of the forks capture after card 037 (pull requests from
// forks): the lab tells #11 from the fork itself, so its head, the fork's
// branches and the deleted fork's null head.repo match.

func forksDeclarations() []Declared {
	const (
		nested = "a fork's parent and source are the repository schema, which fields.txt cuts as it cuts head.repo and base.repo; X-Twin-Omitted-Fields lists top-level fields only (docs/rest-organisation.md)"
		etag   = "header etag"
		weak   = "GitHub sent a weak ETag for this list of pull requests (one of them from a fork); the twin's ETags are strong"
	)
	d := make([]Declared, 0, 6)
	d = append(d, Declared{Cause: causeWeakETag, Reason: weak, Scenario: scForks, Steps: []int{33}, Where: etag, Kind: DivFormat})
	for _, f := range []string{"size", "license", "allow_forking", "web_commit_signoff_required", "pull_request_creation_policy"} {
		d = append(d, Declared{Cause: causeNested, Reason: nested, Scenario: scForks, Where: "body.parent." + f + "|body.source." + f, Kind: DivMissing})
	}
	return d
}
