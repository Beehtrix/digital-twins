package agreement

import (
	"fmt"
	"net/http"
	"strings"
)

// readTeam reads a team's updatedAt, "org/slug", over both APIs, or nothing
// while it doesn't exist.
func (b *bumpRun) readTeam(out map[string]string, s, name string) {
	org, slug, _ := strings.Cut(name, "/")
	r := b.cl.get(b.owner, "/orgs/"+org+"/teams/"+slug)
	if r.status == http.StatusNotFound {
		return // not created yet, or deleted
	}
	out[s+" (REST)"] = str(obj(r.body)["updated_at"])
	team := obj(obj(b.gql(fmt.Sprintf(`{ %s { team(slug: %q) { updatedAt } } }`, gqlOrg(org), slug))["organization"])["team"])
	out[s+" (GraphQL)"] = str(team["updatedAt"])
}

// teamCases are the team events (card 070, believed: docs/domain.md
// "Teams"). Creating a team sets its updatedAt and editing it bumps it; its
// members and repositories don't, and nothing else moves (engineering, the
// base world's team, is watched for that).
func teamCases() []bumpCase {
	const qa = `"org":"acme","team":"qa"`
	return []bumpCase{
		{name: "team created", typ: "team_created", watch: []string{"team acme/engineering", "team acme/qa"},
			event: fixed(`{"actor":"owen","type":"team_created","payload":{"org":"acme","name":"QA","privacy":"closed"}}`), want: subjects("team acme/qa")},
		{name: "team changed", typ: "team_changed", event: fixed(`{"actor":"owen","type":"team_changed","payload":{` + qa + `,"description":"Testing"}}`), want: subjects("team acme/qa")},
		{name: "team member added", typ: "team_member_added", event: fixed(`{"actor":"owen","type":"team_member_added","payload":{` + qa + `,"member":"alice","role":"member"}}`), want: nothing},
		{name: "team member removed", typ: "team_member_removed", event: fixed(`{"actor":"owen","type":"team_member_removed","payload":{` + qa + `,"member":"alice"}}`), want: nothing},
		{name: "team repository added", typ: "team_repo_added", event: fixed(`{"actor":"owen","type":"team_repo_added","payload":{` + qa + `,"repo":"acme/api","permission":"admin"}}`), want: nothing},
		{name: "team repository removed", typ: "team_repo_removed", event: fixed(`{"actor":"owen","type":"team_repo_removed","payload":{` + qa + `,"repo":"acme/api"}}`), want: nothing},
		// Card 077 (believed): neither bumps the team.
		{name: "teams given a repository", typ: "teams_repo_granted", event: fixed(`{"actor":"owen","type":"teams_repo_granted","payload":{"org":"acme","teams":["qa","engineering"],"repo":"acme/ops","permission":"triage"}}`), want: nothing},
		{name: "team review assignment changed", typ: "team_review_assignment_changed", event: fixed(`{"actor":"owen","type":"team_review_assignment_changed","payload":{` + qa + `,"enabled":true,"algorithm":"load_balance"}}`), want: nothing},
		{name: "team deleted", typ: "team_deleted", event: fixed(`{"actor":"owen","type":"team_deleted","payload":{` + qa + `}}`), want: nothing},
	}
}
