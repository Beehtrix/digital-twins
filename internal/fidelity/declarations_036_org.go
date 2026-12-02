package fidelity

// Card 036 (outside collaborators, repository invitations and org reads)
// served the org-reads reads that were "not implemented" (users/{u}/repos
// with type=member and all), which show an earlier cause at new steps: weak
// ETags (nothing to fix). Card 036's own causes are gone, and card 033
// modelled auto_init's commit time, the other one these steps showed.

func orgReadsDeclarations() []Declared {
	const weak = "GitHub marks an ETag weak when it streams the body, which depends on its servers, not the resource (docs/rate-limits.md): the anonymous users/{u}/repos?type=member reads"
	return []Declared{
		{Cause: causeWeakETag, Reason: weak, Scenario: scOrgReads, Steps: []int{31, 35}, Where: "header etag", Kind: DivFormat},
	}
}
