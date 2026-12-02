package fidelity

// Card 036 (outside collaborators, repository invitations and org reads)
// served the org-reads reads that were "not implemented" (users/{u}/repos
// with type=member and all), which show two earlier causes at new steps:
// auto_init's commit time (card 033's cause) and weak ETags (nothing to fix).
// Card 036's own causes are gone; when card 033 models auto_init's commit,
// drop the first declaration here, and this file with the second.

func orgReadsDeclarations() []Declared {
	const (
		autoInit = "GitHub commits the README of an auto_init repository a second or two after creating it, and updated_at is that commit's; users/{u}/repos?type=member and all (served since card 036) are the first reads of sandbox-a's and sandbox-b's (card 033)"
		weak     = "GitHub marks an ETag weak when it streams the body, which depends on its servers, not the resource (docs/rate-limits.md): the anonymous users/{u}/repos?type=member reads"
	)
	return []Declared{
		{Cause: causeAutoInit, Reason: autoInit, Scenario: scOrgReads, Steps: []int{29}, Where: "body[*].updated_at", Kind: DivOrder},
		{Cause: causeWeakETag, Reason: weak, Scenario: scOrgReads, Steps: []int{31, 35}, Where: "header etag", Kind: DivFormat},
	}
}
