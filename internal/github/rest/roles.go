package rest

import "time"

// orgRole is one of GitHub's predefined organisation roles: the same records
// for every organisation on the Free plan, so documented constants, not
// modelled. Captured 2026-12-03 (org-users, GET
// /orgs/{org}/organization-roles as the owner): ten roles, source
// "Predefined", organization null, ordered by name. A role GitHub adds later
// shows up in a new capture, not here.
type orgRole struct {
	id          int64
	name        string
	description string
	baseRole    string // "" is null
	permissions []string
	created     time.Time
	updated     time.Time
}

// baseRead is the read base role, which three roles build on.
const baseRead = "read"

func roleTime(y int, mo time.Month, d, h, mi, sec int) time.Time {
	return time.Date(y, mo, d, h, mi, sec, 0, time.UTC)
}

// predefinedRoles are the Free plan's organisation roles, in GitHub's order.
func predefinedRoles() []orgRole {
	repo := roleTime(2023, time.June, 29, 16, 47, 29)
	all := func(id int64, access, base string) orgRole {
		return orgRole{
			id: id, name: "all_repo_" + base,
			description: "Grants " + access + " access to all repositories in the organization.",
			baseRole:    base, permissions: []string{}, created: repo, updated: repo,
		}
	}
	moderate := all(105920, "Moderate", "moderate")
	moderate.created, moderate.updated = roleTime(2026, time.November, 5, 23, 9, 44), roleTime(2026, time.November, 5, 23, 9, 44)
	return []orgRole{
		all(8136, "admin", "admin"),
		all(8135, "maintenance", "maintain"),
		moderate,
		all(8132, baseRead, baseRead),
		all(8133, "triage", "triage"),
		all(8134, "write", "write"),
		{
			id: 33679, name: "app_manager",
			description: "Grants the ability to manage all GitHub Apps owned by an organization.",
			permissions: []string{}, created: roleTime(2025, time.February, 11, 14, 55, 18), updated: roleTime(2025, time.February, 11, 14, 55, 18),
		},
		{
			id: 26237, name: "ci_cd_admin",
			description: "Grants admin access to manage Actions policies, runners, runner groups, network configurations, secrets, variables, and usage metrics for an organization.",
			permissions: []string{
				"read_organization_actions_usage_metrics", "write_organization_actions_secrets",
				"write_organization_actions_settings", "write_organization_actions_variables",
				"write_organization_network_configurations", "write_organization_runner_custom_images",
				"write_organization_runners_and_runner_groups",
			},
			created: roleTime(2024, time.September, 24, 17, 57, 43), updated: roleTime(2024, time.September, 24, 17, 57, 43),
		},
		{
			id: 82849, name: "open_source_license_manager", baseRole: baseRead,
			description: "Grants the ability to review open-source license compliance closure requests and update repository license policies.",
			permissions: []string{
				"review_license_compliance_closure_requests", "view_license_compliance_closure_requests",
				"view_repository_license_policy",
			},
			created: roleTime(2026, time.June, 5, 15, 17, 33), updated: roleTime(2026, time.June, 5, 15, 17, 33),
		},
		{
			id: 138, name: "security_manager", baseRole: baseRead,
			description: "Grants the ability to manage security policies, security alerts, and security configurations for an organization and all its repositories.",
			permissions: []string{
				"delete_alerts_code_scanning", "org_bypass_code_scanning_dismissal_requests",
				"org_bypass_dependabot_alert_dismissal_requests", "org_bypass_secret_scanning_closure_requests",
				"org_review_and_manage_secret_scanning_bypass_requests",
				"org_review_and_manage_secret_scanning_closure_requests", "publish_repository_advisories",
				"read_code_quality", "read_code_scanning", "read_repository_advisories", "resolve_dependabot_alerts",
				"resolve_secret_scanning_alerts", "review_org_code_scanning_dismissal_requests",
				"review_org_dependabot_alert_dismissal_requests", "triage_repository_advisories",
				"view_dependabot_alerts", "view_org_code_scanning_dismissal_requests",
				"view_org_dependabot_alert_dismissal_requests", "view_secret_scanning_alerts", "write_code_quality",
				"write_code_scanning", "write_repository_advisories",
			},
			created: roleTime(2021, time.September, 10, 20, 3, 57), updated: roleTime(2024, time.May, 15, 23, 50, 27),
		},
	}
}

// obj is the role as organization-role, in the capture's field order.
func (r orgRole) obj() *obj {
	o := newObj().set("id", r.id).set("name", r.name).set("description", r.description).
		set("permissions", r.permissions).set("organization", nil).
		set("created_at", timestamp(r.created)).set("updated_at", timestamp(r.updated)).
		set("source", "Predefined")
	if r.baseRole == "" {
		return o.set("base_role", nil)
	}
	return o.set("base_role", r.baseRole)
}
