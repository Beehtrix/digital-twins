package world_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// The orders of card 035 on ties (captured: captures/20261202T040720Z-pr-orders):
// sync-window's pull requests #1 to #5, #7 and #8 have one comment each and #6
// five, all in one second, so both orders break ties by ID in their
// direction, and pages that split a tie lose and repeat nothing.
func TestOrdersOnTies(t *testing.T) {
	t.Parallel()
	s := newStoryTwin(t, "sync-window")
	byCount := []string{"1", "2", "3", "4", "5", "7", "8", "6"}
	byCountDesc := slices.Clone(byCount)
	slices.Reverse(byCountDesc)

	// REST popularity, and GraphQL COMMENTS on one page: its cursors don't page.
	pulls := "/repos/" + world.RepoSync + "/pulls?state=all&sort=popularity"
	wantList(t, "REST popularity", numbersOf(items(s.listAll(pulls+"&per_page=3"))), byCount)
	wantList(t, "REST popularity desc", numbersOf(items(s.listAll(pulls+"&direction=desc&per_page=3"))), byCountDesc)
	const byComments = `query($after: String) { repository(owner: "acme", name: "sync") {
		pullRequests(first: 100, after: $after, orderBy: {field: COMMENTS, direction: %s}) { pageInfo { hasNextPage endCursor } nodes { number } } } }`
	wantList(t, "GraphQL COMMENTS ASC", numbersOf(nodes(s.gqlAll(fmt.Sprintf(byComments, "ASC"), "repository", "pullRequests"))), byCount)
	wantList(t, "GraphQL COMMENTS DESC", numbersOf(nodes(s.gqlAll(fmt.Sprintf(byComments, "DESC"), "repository", "pullRequests"))), byCountDesc)

	// #6's five same-second comments by updatedAt, two to a page.
	byID := field(items(s.listAll("/repos/"+world.RepoSync+"/issues/6/comments")), "id")
	if len(byID) != 5 {
		t.Fatalf("#6's comments: %v", byID)
	}
	desc := slices.Clone(byID)
	slices.Reverse(desc)
	const byUpdated = `query($after: String) { repository(owner: "acme", name: "sync") { pullRequest(number: 6) {
		comments(first: 2, after: $after, orderBy: {field: UPDATED_AT, direction: %s}) { pageInfo { hasNextPage endCursor } nodes { databaseId } } } } }`
	asc := s.gqlAll(fmt.Sprintf(byUpdated, "ASC"), "repository", "pullRequest", "comments")
	wantList(t, "comments UPDATED_AT ASC", field(nodes(asc), "databaseId"), byID)
	wantList(t, "comments UPDATED_AT DESC", field(nodes(s.gqlAll(fmt.Sprintf(byUpdated, "DESC"), "repository", "pullRequest", "comments")), "databaseId"), desc)
	if len(asc) != 3 {
		t.Errorf("comments UPDATED_AT ASC: %d pages, want 3", len(asc))
	}
}
