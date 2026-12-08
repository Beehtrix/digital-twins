package orgproj

import (
	"context"
	"fmt"

	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
)

// Reads for search (card 071): everything a search could find, with the
// counts its qualifiers and sorts read. The search itself (the query, the
// match and the order) is internal/github/search's; the twin's world is
// small, so it reads every candidate and filters in Go.

// everything is a page size larger than any listing the twin holds.
const everything = 1 << 30

// SearchRepo is a repository as search sees it: what the viewer can read of
// it, with its star and fork counts (stars: and forks:, sort=stars and
// sort=forks).
type SearchRepo struct {
	Repo
	Stars, Forks int
}

// SearchableRepos is every repository the viewer can read, by ID: search
// never finds one they can't (a private repository only for those who can
// read it, as every listing).
func (r *Reader) SearchableRepos(ctx context.Context, v Viewer) ([]SearchRepo, error) {
	page, err := r.VisibleRepos(ctx, v, RepoQuery{Sort: SortID, Page: projection.PageArgs{Size: everything}})
	if err != nil {
		return nil, fmt.Errorf("searchable repositories: %w", err)
	}
	out := make([]SearchRepo, len(page.Items))
	for i, repo := range page.Items {
		stars, _, err := r.StarCounts(ctx, repo.ID)
		if err != nil {
			return nil, err
		}
		forks, err := r.ForkCount(ctx, repo.ID)
		if err != nil {
			return nil, err
		}
		out[i] = SearchRepo{Repo: repo, Stars: stars, Forks: forks}
	}
	return out, nil
}

// SearchAccount is a user or an organisation as search sees it: the
// account, with its follower count (followers:, sort=followers) and its
// public repositories (repos:, sort=repositories).
type SearchAccount struct {
	Account
	Followers, PublicRepos int
}

// SearchableAccounts is every user and organisation, by ID, as GET /users
// lists them (AllAccounts: no bots). Accounts are public, so every viewer
// gets the same.
func (r *Reader) SearchableAccounts(ctx context.Context) ([]SearchAccount, error) {
	all, _, err := r.AllAccounts(ctx, 0, everything)
	if err != nil {
		return nil, fmt.Errorf("searchable accounts: %w", err)
	}
	out := make([]SearchAccount, len(all))
	for i, a := range all {
		followers, _, err := r.FollowCounts(ctx, a.ID)
		if err != nil {
			return nil, err
		}
		repos, err := r.PublicRepoCount(ctx, a.Login)
		if err != nil {
			return nil, err
		}
		out[i] = SearchAccount{Account: a, Followers: followers, PublicRepos: repos}
	}
	return out, nil
}
