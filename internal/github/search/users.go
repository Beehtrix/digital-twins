package search

import (
	"slices"
	"strings"

	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

// in: fields of a user. email is the public email.
const (
	inLogin = "login"
	inEmail = "email"
)

// Users is a parsed user search.
type Users struct {
	terms   [][]string
	negated []bool
	in      []string
	filters []func(orgproj.SearchAccount) bool
}

// ParseUsers reads a user search. The qualifiers modelled are
// in:login,name,email, type:user|org, repos: (public repositories),
// followers:, created:, location: and fullname:, each negatable with "-"
// but in:. language: (the languages of a user's repositories, which the
// twin doesn't detect), is:sponsorable and GitHub's other qualifiers are not
// implemented.
func ParseUsers(q string) (Users, error) {
	p, err := parse(q)
	if err != nil {
		return Users{}, err
	}
	out := Users{terms: p.terms, negated: p.negated}
	for _, t := range p.qualifiers {
		if t.key == "in" {
			f, err := fields(t, inLogin, inName, inEmail)
			if err != nil {
				return Users{}, err
			}
			out.in = append(out.in, f...)
			continue
		}
		f, err := userFilter(t)
		if err != nil {
			return Users{}, err
		}
		if t.negated {
			out.filters = append(out.filters, func(a orgproj.SearchAccount) bool { return !f(a) })
		} else {
			out.filters = append(out.filters, f)
		}
	}
	return out, nil
}

// userFilter is a filtering qualifier's test.
func userFilter(t token) (func(orgproj.SearchAccount) bool, error) {
	switch t.key {
	case "type":
		kind := map[string]string{"user": orgproj.KindUser, "org": orgproj.KindOrganization}[strings.ToLower(t.value)]
		if kind == "" {
			return nil, badValue(t)
		}
		return func(a orgproj.SearchAccount) bool { return a.Kind == kind }, nil
	case "repos", "followers":
		in, err := intRange(t)
		if err != nil {
			return nil, err
		}
		if t.key == "repos" {
			return func(a orgproj.SearchAccount) bool { return in(a.PublicRepos) }, nil
		}
		return func(a orgproj.SearchAccount) bool { return in(a.Followers) }, nil
	case qualCreated:
		in, err := dateRange(t)
		return func(a orgproj.SearchAccount) bool { return in(a.CreatedAt) }, err
	case "location", "fullname":
		term := words(t.value)
		if len(term) == 0 {
			return nil, badValue(t)
		}
		return func(a orgproj.SearchAccount) bool {
			v := a.Location
			if t.key == "fullname" {
				v = a.Name
			}
			return v != nil && contains(*v, term)
		}, nil
	}
	return nil, notImplemented(t)
}

// Match says whether an account meets the search. Its keywords are looked
// for in the login, the name and the public email unless in: says which
// (believed: GitHub's docs).
func (us *Users) Match(a orgproj.SearchAccount) bool {
	for _, f := range us.filters {
		if !f(a) {
			return false
		}
	}
	in := us.in
	if len(in) == 0 {
		in = []string{inLogin, inName, inEmail}
	}
	for i, term := range us.terms {
		found := slices.ContainsFunc(in, func(f string) bool { return userHas(a, f, term) })
		if found == us.negated[i] {
			return false
		}
	}
	return true
}

func userHas(a orgproj.SearchAccount, field string, term []string) bool {
	switch field {
	case inLogin:
		return contains(a.Login, term)
	case inName:
		return a.Name != nil && contains(*a.Name, term)
	}
	return a.Email != nil && contains(*a.Email, term)
}

// User sorts (GitHub's description).
const (
	SortFollowers    = "followers"
	SortRepositories = "repositories"
	SortJoined       = "joined"
)

// SortUsers orders accounts in place as SortRepos does: followers,
// repositories (public ones) or joined (created_at), and otherwise best
// match. Every result scores 1.0 (as on GitHub, captured), so best match is
// GitHub's order among equal scores: the most public repositories first,
// then newest (highest ID) first, which is sort=repositories in its default
// descending order, whatever order asks (bestMatchUsers).
func SortUsers(accounts []orgproj.SearchAccount, sort, order string) {
	var key func(orgproj.SearchAccount) int64
	switch sort {
	case SortFollowers:
		key = func(a orgproj.SearchAccount) int64 { return int64(a.Followers) }
	case SortRepositories:
		key = func(a orgproj.SearchAccount) int64 { return int64(a.PublicRepos) }
	case SortJoined:
		key = func(a orgproj.SearchAccount) int64 { return unixNano(a.CreatedAt) }
	default:
		key, order = bestMatchUsers, "desc"
	}
	sortBy(accounts, key, func(a orgproj.SearchAccount) int64 { return a.ID }, order)
}

// bestMatchUsers is user search's order among equal scores, believed (card
// 086): public repositories, then ID, both descending. It fits the one
// order captured, ghtwin in:login (org-users 178 and its repeats: ghtwin-lab
// with 2 public repositories, then ghtwin-bravo, ghtwin-alpha and
// ghtwin-admin with none, newest first), but so does organisations first,
// then users newest first; scripts/capture/search.sh (not yet run) searches
// ghtwin type:user, where the two differ only if a user owns a public
// repository, and is what settles it. The repository searches' best-match
// ties fit no rule (causeBestMatch in internal/fidelity), so this one is
// users' only.
func bestMatchUsers(a orgproj.SearchAccount) int64 { return int64(a.PublicRepos) }

// Describe is the error's text for the twin's 501: what of the query isn't
// implemented.
func Describe(err error) string {
	return strings.TrimPrefix(err.Error(), ErrNotImplemented.Error()+": ")
}
