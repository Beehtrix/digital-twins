package rest

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // localZone's offsets on any host, so the binary stays hermetic

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/github/urls"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

// Representations of accounts: the simple-user a member, an owner and a
// collaborator are, the public-user of GET /user and /users/{user}, and an
// organisation as organization-simple (in lists) and organization-full.
// Each is built as an obj and decoded into the generated type by the
// operation (rep.go), so it can't hold a field fields.txt doesn't serve.

func timestamp(t time.Time) string { return projection.FormatTime(t) }

// localZone is the time zone of the few timestamps GitHub renders in local
// time rather than UTC: an organisation invitation's created_at (and an App
// installation's created_at and updated_at, not served). Every one captured
// is in +11:00 with milliseconds, "2026-11-28T23:54:52.000+11:00"
// (org-users 001, 015, 616; scopes 063), Melbourne's summer offset, where the
// lab's owner set up the org and its App. Believed: the zone is the viewer's
// or the inviter's profile time zone (both were the owner in every capture);
// the twin models no profile time zones, so it uses Melbourne for everyone.
// time/tzdata is embedded, so the offset follows the date (+10:00 in winter)
// on any host.
const localZone = "Australia/Melbourne"

// localTimestamp is t in localZone with milliseconds, as GitHub renders an
// organisation invitation's created_at.
func localTimestamp(t time.Time) (string, error) {
	loc, err := time.LoadLocation(localZone)
	if err != nil {
		return "", fmt.Errorf("local timestamp: %w", err)
	}
	return t.In(loc).Format("2006-01-02T15:04:05.000-07:00"), nil
}

func avatar(id int64) string { return urls.Avatar(id, nil) }

func optString(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

// simpleUser is the simple-user of an account: a member, an owner, a
// collaborator's identity. type is "Organization" for an organisation (a
// repository's owner) and "Bot" for an App's bot.
//
// A bot's login ends "[bot]", escaped in its API URLs, and its page and
// avatar are its App's (observed 2026-11-29 on
// copilot-pull-request-reviewer[bot]: url /users/copilot-pull-request-reviewer%5Bbot%5D,
// html_url https://github.com/apps/copilot-pull-request-reviewer and avatar
// /in/<app id>). The twin gives a bot its App's ID, so the avatar is by ID.
func (x *exchange) simpleUser(a orgproj.Actor) *obj {
	html, av := webURL+a.Login, avatar(a.ID)
	if slug, ok := strings.CutSuffix(a.Login, orgdomain.BotSuffix); ok && a.Kind == orgproj.KindBot {
		html, av = webURL+"apps/"+slug, urls.AppAvatar(a.ID, nil)
	}
	o := newObj().
		set("login", a.Login).set("id", a.ID).set("node_id", a.NodeID()).
		set("avatar_url", av).set("gravatar_id", gravatarID).
		set("url", x.userAPI(a)).set("html_url", html)
	for _, t := range accountTemplates() {
		o.set(t.field, x.userAPI(a)+t.suffix)
	}
	return o.set("type", a.Kind).set("user_view_type", userViewType).set("site_admin", siteAdmin(a))
}

// permissions is the permissions object of a permission: cumulative flags
// (believed from the docs, observed for write: push, triage and pull; and
// for read: pull only). None is all false.
func permissions(p orgdomain.Permission) *obj {
	return newObj().
		set("admin", p.AtLeast(orgdomain.Admin)).
		set("maintain", p.AtLeast(orgdomain.Maintain)).
		set("push", p.AtLeast(orgdomain.Write)).
		set("triage", p.AtLeast(orgdomain.Triage)).
		set("pull", p.AtLeast(orgdomain.Read))
}

// roleName is the role of a permission as REST names it, and "" for none
// (observed 2026-11-29: a user with no access has role_name "").
func roleName(p orgdomain.Permission) string {
	if p == orgdomain.None {
		return ""
	}
	return string(p)
}

// legacyPermission is the permission attribute of the collaborator
// permission endpoint: admin, write, read or none, with maintain as write
// and triage as read (from the spec's description).
func legacyPermission(p orgdomain.Permission) string {
	switch p {
	case orgdomain.Admin:
		return "admin"
	case orgdomain.Maintain, orgdomain.Write:
		return "write"
	case orgdomain.Triage, orgdomain.Read:
		return "read"
	case orgdomain.None:
	}
	return "none"
}

// collaborator is a collaborator: the simple-user fields with the
// collaborator's permissions and role.
func (x *exchange) collaborator(a orgproj.Account, p orgdomain.Permission) *obj {
	return x.simpleUser(a.Actor).set("permissions", permissions(p)).set("role_name", roleName(p))
}

// publicUser is the public-user of GET /users/{user}. publicRepos is the
// number of public repositories the account owns. withNotificationEmail adds
// the field GET /user has beyond it (observed 2026-11-29: always null). The
// profile's unset fields are null, but blog, which is "" (observed; card 067
// for the rest).
func (x *exchange) publicUser(a orgproj.Account, p orgproj.Profile, publicRepos int, withNotificationEmail bool) *obj {
	blog := any(userBlog)
	if p.Blog != nil {
		blog = *p.Blog
	}
	var hireable any
	if p.Hireable != nil {
		hireable = *p.Hireable
	}
	o := x.simpleUser(a.Actor).
		set("name", optString(a.Name)).set("company", optString(p.Company)).set("blog", blog).
		set("location", optString(a.Location)).set("email", optString(a.Email)).
		set("hireable", hireable).set("bio", optString(a.Description)).set("twitter_username", optString(p.TwitterUsername)).
		set("public_repos", publicRepos).set("public_gists", accountCount(a.Actor)).
		set("followers", accountCount(a.Actor)).set("following", accountCount(a.Actor)).
		set("created_at", timestamp(a.CreatedAt)).set("updated_at", timestamp(a.UpdatedAt))
	return o.setIf(withNotificationEmail, "notification_email", nil)
}

// orgSimple is organization-simple: an organisation in a list or inside a
// membership.
func (x *exchange) orgSimple(a orgproj.Account) *obj {
	o := newObj().
		set("login", a.Login).set("id", a.ID).set("node_id", a.NodeID()).
		set("url", x.orgAPI(a.Actor))
	for _, t := range orgTemplates() {
		o.set(t.field, x.orgAPI(a.Actor)+t.suffix)
	}
	return o.set("avatar_url", avatar(a.ID)).set("description", optString(a.Description))
}

// orgFull is organization-full, in the three tiers GitHub shows (observed
// 2026-11-29 for an owner, a plain member, a non-member and an anonymous
// caller):
//
//   - everyone gets the profile and the public repository count;
//   - a member also gets the plan, the private repository counts and the
//     members_can_* flags, and the two owner-only settings
//     (default_repository_permission, two_factor_requirement_enabled) as null;
//   - an owner gets the settings' values, and
//     secret_scanning_validity_checks_enabled, which no one else gets (an
//     overlay field: overlay.txt).
//
// An organisation with no name has no name key at all (observed). Fields not
// modelled (billing_email, disk_usage, the *_enabled_for_new_repositories
// flags and the rest) aren't in the generated type.
func (x *exchange) orgFull(o orgproj.Org) *obj {
	r := x.orgSimple(o.Account)
	r.setIf(o.Name != nil, "name", optString(o.Name))
	r.set("company", nil).set("blog", nil).set("location", optString(o.Location)).
		set("email", optString(o.Email)).set("twitter_username", nil).set("is_verified", verified(o.Account)).
		set("public_repos", o.PublicRepos).set("public_gists", accountCount(o.Actor)).
		set("followers", accountCount(o.Actor)).set("following", accountCount(o.Actor)).
		set("html_url", webURL+o.Login).
		set("created_at", timestamp(o.CreatedAt)).set("updated_at", timestamp(o.UpdatedAt)).
		set("archived_at", nil).set("type", o.Kind)
	m := o.Member
	if m == nil {
		return r
	}
	r.set("total_private_repos", m.PrivateRepos).set("owned_private_repos", m.PrivateRepos)
	if m.Plan != nil {
		r.set("plan", newObj().set("name", m.Plan.Name).set("space", m.Plan.Space).
			set("private_repos", m.Plan.PrivateRepos).set("filled_seats", m.FilledSeats).set("seats", m.Plan.Seats))
	}
	r.set("default_repository_permission", nil).set("two_factor_requirement_enabled", nil)
	if s := o.Settings; s != nil {
		r.set("default_repository_permission", string(s.BasePermission)).
			set("two_factor_requirement_enabled", s.TwoFactorRequired).
			set("secret_scanning_validity_checks_enabled", validityChecks(o))
	}
	return r.set("members_can_create_repositories", m.MembersCanCreateRepos).
		set("members_can_change_repo_visibility", m.MembersCanChangeRepoVisibility).
		set("members_can_fork_private_repositories", m.MembersCanForkPrivateRepos)
}
