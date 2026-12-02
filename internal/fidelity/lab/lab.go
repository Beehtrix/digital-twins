// Package lab recreates the GitHub test org, ghtwin-lab, as a story: the same
// logins, repositories, pull request numbers and contents, with every cause
// the captures in captures/ made, at the moment GitHub says it happened. The
// fidelity replay (internal/fidelity) loads it and reads it the way the
// captures read real GitHub, so the twin's answers can be compared with
// GitHub's (docs/fidelity.md).
//
// The test org is one world, and the capture scripts ran in parallel against
// it on 2026-11-29 (reads during pr-bumps, review-decision and bump-timing
// overlapping), so this is one story with a chapter per capture rather than a
// story per capture: each chapter is a list of timed acts, and Tell merges
// them in time order. Within one second, acts keep the order they're listed
// in, which is the order of GitHub's IDs where the capture shows them.
//
// Times come from GitHub's answers: created_at, submitted_at and the like for
// what has one, the response's Date for what hasn't. The setup on 2026-11-28
// wasn't captured: its times come from the repositories' created_at and
// docs/test-org.md, and the account creation times are estimated from the
// accounts' IDs.
package lab

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/consistdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/story"
)

// The test org's accounts and repositories (docs/test-org.md).
const (
	Org            = "ghtwin-lab"
	Admin          = "ghtwin-admin"   // owns the org
	Alpha          = "ghtwin-alpha"   // member, write; usually the author
	Bravo          = "ghtwin-bravo"   // member, write; usually the reviewer
	Charlie        = "ghtwin-charlie" // invited, never accepted (flagged)
	SandboxA       = Org + "/sandbox-a"
	SandboxB       = Org + "/sandbox-b"
	PrivateSandbox = Org + "/private-sandbox"
	PrivateCollab  = Org + "/private-collab"
)

// ErrTell means the lab story failed to tell.
var ErrTell = errors.New("lab story")

// Token is the bearer token the lab issues to a test-org account: obviously
// fake, accepted by the twin and nothing else.
func Token(login string) string { return "fake-token-" + login }

// GHClientID is the GitHub CLI's OAuth app, which minted the personas'
// tokens (`gh auth login`): GitHub names it in X-OAuth-Client-Id.
const GHClientID = "178c6fc778ccc68e1d6a"

// Scopes are the scopes of a persona's token, as X-OAuth-Scopes shows them
// (captured): gh's defaults, and for admin the ones docs/test-org.md asked for.
func Scopes(login string) []string {
	if login == Admin {
		return []string{"admin:org", "delete_repo", "gist", "repo"}
	}
	return []string{"gist", "read:org", "repo"}
}

// InvalidToken is what the capture library sends as the "invalid" persona: a
// well-formed token GitHub doesn't know, and neither does the twin.
const InvalidToken = "ghp_000000000000000000000000000000000000"

// Personas maps the capture library's personas to the tokens the twin knows.
// "anon" is missing: it sends no Authorization header.
func Personas() map[string]string {
	return map[string]string{
		"admin": Token(Admin), "alpha": Token(Alpha), "bravo": Token(Bravo), "charlie": Token(Charlie),
		"invalid": InvalidToken,
	}
}

// act is one cause at one moment.
type act struct {
	at time.Time
	do func(w *story.World)
}

// Tell tells the lab's history from its setup to the last capture.
func Tell() (*story.World, error) {
	var acts []act
	for _, chapter := range [][]act{
		setup(), prBumps(), reviewDecision(), bumpTiming(), ties(), edges(), diffs(), diffLines(),
		// 2026-12-02, one file each (card 029). validation and pr-orders only
		// read, so they have no chapter.
		mergeGate(),
		pushLag(),
		newRepos(),
		mergeOK(),
		reviewExtras(),
		orgReads(),
		forks(),
	} {
		acts = append(acts, chapter...)
	}
	slices.SortStableFunc(acts, func(a, b act) int { return a.at.Compare(b.at) })
	// Every event of an act happens at the act's moment.
	w := story.New(acts[0].at, story.WithStep(0))
	// GitHub's delays, as captured (docs/domain-pull-requests.md).
	w.Delays(consistdomain.Settings{
		UpdatedAtDelay: bumpDelay, MergeableDelay: int(mergeableAfter / time.Second), MergeablePushDelay: mergeableAfterPush,
	})
	for _, a := range acts {
		w.At(a.at)
		a.do(w)
	}
	if err := w.Err(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrTell, err)
	}
	return w, nil
}

// JSONL is the lab's seed.
func JSONL() ([]byte, error) {
	w, err := Tell()
	if err != nil {
		return nil, err
	}
	seed, err := w.JSONL()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrTell, err)
	}
	return seed, nil
}

// The profile text GitHub shows (the scopes capture).
const (
	personaBio     = "Test account for ghtwin-lab. Automation only, not a person."
	orgDescription = "Test org for jay-aye-see-kay/digital-twins. Test data only, automation only."
)

// on is a moment on a day of the lab, UTC, to the second.
func on(day, hour, minute, second int) time.Time {
	return time.Date(2026, time.November, day, hour, minute, second, 0, time.UTC)
}

// at29 is a moment on 2026-11-29, the day of the captures.
func at29(hour, minute, second int) time.Time { return on(29, hour, minute, second) }

// setup is the test org as docs/test-org.md describes it, on 2026-11-28.
// Repository times are their created_at; GitHub's auto_init commit lands two
// seconds later (updated_at and pushed_at), which the twin doesn't model (a
// declared divergence). Account times are GitHub's created_at and
// updated_at (the scopes capture): each persona's bio, and the org's
// description and repository visibility setting, were set by hand a few
// minutes after it was created.
func setup() []act {
	yes := true
	return []act{
		{on(28, 11, 25, 11), user(Admin)},
		{on(28, 11, 28, 25), bio(Admin)},
		{on(28, 11, 31, 45), createOrg},
		{on(28, 11, 44, 42), repo("sandbox-a", "", orgdomain.Public)},
		// "bug" is one of the labels GitHub gives every new repository. The
		// twin doesn't (backlog: default-labels), and pr-bumps labels with it.
		{on(28, 11, 44, 42), func(w *story.World) {
			w.Repo(SandboxA).By(Admin).Label("bug", "d73a4a", "Something isn't working")
		}},
		{on(28, 11, 45, 10), repo("sandbox-b", "", orgdomain.Public)},
		{on(28, 11, 45, 29), repo("private-sandbox", "", orgdomain.Private)},
		{on(28, 12, 5, 57), user(Alpha)},
		{on(28, 12, 8, 31), bio(Alpha)},
		{on(28, 12, 26, 9), func(w *story.World) {
			w.Do(Admin, orgdomain.OrgProfileChanged{Org: Org, Description: new(orgDescription)})
			w.Do(Admin, orgdomain.OrgSettingChanged{Org: Org, MembersCanChangeRepoVisibility: &yes})
		}},
		{on(28, 12, 44, 19), repo("private-collab", "Test data only. Outside collaborator cases.", orgdomain.Private)},
		{on(28, 12, 45, 59), user(Bravo)},
		{on(28, 12, 48, 0), invite(Alpha)},
		{on(28, 12, 48, 29), bio(Bravo)},
		{on(28, 12, 49, 3), invite(Bravo)},
		{on(28, 12, 52, 7), user(Charlie)},
		{on(28, 12, 52, 38), bio(Charlie)},
		{on(28, 13, 0, 0), invite(Charlie)},
		{on(28, 13, 10, 0), func(w *story.World) {
			w.Do(Alpha, orgdomain.InvitationAccepted{Org: Org, Invitee: Alpha})
			w.Do(Bravo, orgdomain.InvitationAccepted{Org: Org, Invitee: Bravo})
		}},
		{on(28, 13, 20, 0), func(w *story.World) {
			for _, r := range []string{SandboxA, SandboxB, PrivateSandbox} {
				for _, u := range []string{Alpha, Bravo} {
					w.Do(Admin, orgdomain.CollaboratorAdded{Repo: r, User: u, Permission: orgdomain.Write})
				}
			}
		}},
		{on(28, 13, 30, 0), func(w *story.World) {
			for _, u := range []string{Admin, Alpha, Bravo, Charlie} {
				w.Do(u, orgdomain.TokenIssued{Token: Token(u), Login: u, Scopes: Scopes(u), OAuthClientID: GHClientID})
			}
		}},
	}
}

// createOrg is the organisation as admin created and configured it.
func createOrg(w *story.World) {
	read, no, yes := orgdomain.Read, false, true
	w.Do(Admin, orgdomain.OrgCreated{Login: Org})
	w.Do(Admin, orgdomain.OrgSettingChanged{
		Org: Org, DefaultRepositoryPermission: &read, TwoFactorRequired: &yes, MembersCanCreateRepositories: &no,
	})
	// GitHub Free, as a member's GET /orgs/{org} shows it.
	w.Do(orgdomain.HarnessActor, orgdomain.OrgPlanSet{Org: Org, Name: "free", Space: 976562499, PrivateRepos: 10000, Seats: 0})
}

func repo(name, description string, visibility orgdomain.Visibility) func(w *story.World) {
	return func(w *story.World) {
		w.Do(Admin, orgdomain.RepoCreated{Owner: Org, Name: name, Visibility: visibility, AutoInit: true, Description: description})
		if visibility == orgdomain.Private {
			// GitHub Free has no wikis for private repositories, so GitHub
			// answers has_wiki false for them; the twin has no plans, so the
			// story turns it off (backlog: plan-derived-features).
			no := false
			w.Do(Admin, orgdomain.RepoSettingsChanged{Repo: Org + "/" + name, HasWiki: &no})
		}
	}
}

func user(login string) func(w *story.World) {
	return func(w *story.World) { w.Do(login, orgdomain.UserCreated{Login: login}) }
}

// bio is a persona setting its bio, by hand after signing up.
func bio(login string) func(w *story.World) {
	return func(w *story.World) { w.Do(login, orgdomain.UserProfileChanged{Login: login, Bio: new(personaBio)}) }
}

func invite(login string) func(w *story.World) {
	return func(w *story.World) {
		w.Do(Admin, orgdomain.MemberInvited{Org: Org, Invitee: login, Role: orgdomain.RoleMember})
	}
}
