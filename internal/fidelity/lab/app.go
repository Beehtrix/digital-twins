package lab

import (
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/story"
)

// The lab's App, ghtwin-app-reader (docs/test-org.md), as GET
// /orgs/{org}/installations shows its installation (captured: org-users 023
// and 624): installed on every repository at 11:55:01 on 2026-11-28 with the
// four repository permissions it started with, then widened to read on the
// 84 the installation holds at 12:27:16 (its created_at and updated_at). Its
// registration time isn't recorded (GET /app needs its JWT): believed a
// minute before. The App is told without a key, homepage or permissions of
// its own: GET /app isn't recorded, so the twin answers "not implemented"
// there rather than invent them (card 081).
const (
	// ReaderApp is the lab App's slug.
	ReaderApp = "ghtwin-app-reader"
	// readerClientID is its client ID (docs/test-org.md).
	readerClientID = "Iv23liUPkZscxJs1XdUs"
)

// readerStartPermissions are the four it was installed with.
func readerStartPermissions() map[string]string {
	return allRead("contents", "issues", "metadata", "pull_requests")
}

// readerPermissions are the installation's 84, every one read.
func readerPermissions() map[string]string {
	return allRead(
		"actions", "actions_variables", "administration", "agent_secrets", "agent_tasks", "agent_variables",
		"artifact_metadata", "attestations", "checks", "code_quality", "codespaces", "codespaces_lifecycle_admin",
		"codespaces_metadata", "contents", "copilot_agent_settings", "custom_properties_for_organizations",
		"dependabot_secrets", "deployments", "discussions", "environments", "issue_fields", "issue_types", "issues",
		"license_compliance_alerts", "members", "merge_queues", "metadata", "org_copilot_content_exclusion",
		"organization_actions_variables", "organization_administration", "organization_agent_secrets",
		"organization_agent_variables", "organization_announcement_banners", "organization_api_insights",
		"organization_campaigns", "organization_code_scanning_dismissal_requests", "organization_codespaces",
		"organization_codespaces_secrets", "organization_codespaces_settings",
		"organization_copilot_agent_settings", "organization_copilot_metrics", "organization_copilot_requests",
		"organization_copilot_seat_management", "organization_copilot_spaces", "organization_credentials",
		"organization_custom_org_roles", "organization_custom_properties", "organization_custom_roles",
		"organization_dependabot_dismissal_requests", "organization_dependabot_secrets", "organization_events",
		"organization_external_properties_for_repos", "organization_hooks",
		"organization_innersource_vulnerabilities", "organization_ip_allow_list", "organization_models",
		"organization_network_configurations", "organization_personal_access_token_requests",
		"organization_personal_access_tokens", "organization_plan", "organization_private_registries",
		"organization_projects", "organization_runner_custom_images",
		"organization_secret_scanning_bypass_requests", "organization_secrets", "organization_self_hosted_runners",
		"organization_user_blocking", "organization_verifiable_domains", "packages", "pages", "pull_requests",
		"repo_secret_scanning_dismissal_requests", "repository_advisories", "repository_custom_properties",
		"repository_hooks", "repository_license_policy", "repository_projects", "secret_scanning_alerts",
		"secret_scanning_bypass_requests", "secret_scanning_dismissal_requests", "secrets", "security_events",
		"statuses", "vulnerability_alerts",
	)
}

func allRead(names ...string) map[string]string {
	out := make(map[string]string, len(names))
	for _, n := range names {
		out[n] = "read"
	}
	return out
}

func registerReader(w *story.World) {
	w.Do(Admin, orgdomain.AppRegistered{Slug: ReaderApp, Name: ReaderApp, Owner: Org, ClientID: readerClientID})
}

func installReader(w *story.World) {
	w.Do(Admin, orgdomain.AppInstalled{App: ReaderApp, Org: Org, Selection: orgdomain.SelectionAll, Permissions: readerStartPermissions()})
}

func widenReader(w *story.World) {
	w.Do(Admin, orgdomain.AppInstallationChanged{App: ReaderApp, Org: Org, Selection: orgdomain.SelectionAll, Permissions: readerPermissions()})
}
