package fidelity

// Card 034 (pending reviews, file comments and dismissals) removes these:
// the review-extras capture.

const (
	causePending   = "pending reviews are not modelled"
	causeFileLevel = "file-level review comments are not modelled"
)

func reviewExtrasDeclarations() []Declared {
	const (
		pending = "bravo's review was pending from 04:08:48 to 04:09:11: bravo saw it and its line comment (REST reviews and review comments, GraphQL reviews and threads, reviews/{id} and its comments), alpha got 404 for it but its comment counted in alpha's review_comments; on submission the comment kept its pending created_at. The twin has no pending reviews, so the lab tells the review as submitted at 04:09:11 with the comment made then (card 034)"
		file    = "admin's file-level comment (subject_type file, 04:09:24) has no event, so it is missing from every list of review comments, reviews, threads and latest reviews after it, and the lists' items shift (card 034)"
	)
	const reviews = "body.review_comments|body.data.repository.pullRequest.totalCommentsCount|body[*|body.data.repository.pullRequest.reviews*|body.data.repository.pullRequest.reviewThreads*|body.data.repository.pullRequest.latestReviews*|body.data.repository.pullRequest.latestOpinionatedReviews*"
	return []Declared{
		{Cause: causePending, Reason: pending, Scenario: scReviewExtras, Steps: []int{8, 18, 19}, Where: reviews},
		{Cause: causePending, Reason: pending, Scenario: scReviewExtras, Steps: []int{20, 21, 22}, Where: WhereRequest, Kind: DivUnbound},
		{Cause: causePending, Reason: pending, Scenario: scReviewExtras, Steps: []int{28}, Where: "body[*].updated_at", Kind: DivOrder},
		{Cause: causeFileLevel, Reason: file, Scenario: scReviewExtras, FromStep: 39, Where: reviews},
	}
}
