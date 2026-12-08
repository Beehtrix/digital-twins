package lab

import (
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/story"
)

// firstOrg is one of GitHub's first organisations as GET /organizations
// lists it: its login and its description, null (nil) or a string, the
// empty one included, as recorded.
type firstOrg struct {
	login       string
	description *string
}

// firstOrgs are the organisations of GitHub's first page of GET
// /organizations, in ID order, as captures/20261203T131638Z-org-users
// recorded them (step 132): the records the list pages through, no more
// (card 065). Their IDs on GitHub run from 81 to 3428; the twin's come from
// the sequence, smaller than the lab's own, which is all the recording's
// placeholders ask.
func firstOrgs() []firstOrg {
	none := func() *string { return nil }
	s := func(v string) *string { return &v }
	return []firstOrg{
		{"engineyard", s("")},
		{"ministrycentered", s("")},
		{"collectiveidea", s("We build software to solve real problems.")},
		{"ogc", s("")},
		{"sevenwire", s("")},
		{"entryway", s("")},
		{"merb", none()},
		{"moneyspyder", none()},
		{"sproutit", none()},
		{"wrenchlabs", none()},
		{"ipvideomarketinfo", s("")},
		{"revelation", s("")},
		{"railslove", s("We're an agile team building new products for the web. And oh boy, we're kind of good at it. Want to work with us?")},
		{"railsdog", s("Leading Spree Commerce Integration Partner")},
		{"netguru", s("Building software for world changers")},
		{"animikii", s("")},
		{"cdr", s("New home @coder ")},
		{"sauspiel", s("")},
		{"wherecloud", s("")},
		{"lincolnloop", s("Makers of high performance web applications.")},
		{"notch8-old", s("")},
		{"edgecase", s("")},
		{"galaxycats", s("")},
		{"standout", s("")},
		{"trabian", s("")},
		{"wesabe", none()},
		{"aktagon", s("")},
		{"UntoThisLast", none()},
		{"gumgum", s("")},
		{"caring", s("")},
	}
}

// orgUsers is captures/20261203T131638Z-org-users: reads only, but GET
// /organizations pages through GitHub's first organisations, which the lab
// tells as the harness's, with no members, in 2008 (their created_at isn't
// in the recording; GitHub's organisations began in 2010, but only their
// order matters here, before the lab's own organisation).
func orgUsers() []act {
	return []act{
		{time.Date(2008, time.January, 1, 0, 0, 0, 0, time.UTC), func(w *story.World) {
			for _, o := range firstOrgs() {
				w.Do(orgdomain.HarnessActor, orgdomain.OrgCreated{Login: o.login, Description: o.description})
			}
		}},
	}
}
