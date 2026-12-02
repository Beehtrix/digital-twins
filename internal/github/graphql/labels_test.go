package graphql

import "testing"

// Repository.labels (card 033): GitHub's ten default labels on every new
// repository, then the repository's own, by creation unless orderBy says.
func TestRepositoryLabels(t *testing.T) {
	t.Parallel()
	f := newBase(t)
	f.append(`{"actor":"owen","type":"repo_created","payload":{"owner":"acme","name":"fresh","visibility":"public"}}`)
	f.ask("owen", `{ repository(owner: "acme", name: "fresh") { labels(first: 3) { totalCount nodes { name color isDefault } } } }`).
		want(t, `{"repository":{"labels":{"totalCount":10,"nodes":[
			{"name":"accessibility","color":"f143ab","isDefault":true},
			{"name":"bug","color":"d73a4a","isDefault":true},
			{"name":"documentation","color":"0075ca","isDefault":true}]}}}`)
	f.ask("owen", `{ repository(owner: "acme", name: "fresh") { labels(first: 2, orderBy: {field: NAME, direction: DESC}) { nodes { name } } } }`).
		want(t, `{"repository":{"labels":{"nodes":[{"name":"wontfix"},{"name":"question"}]}}}`)
	f.ask("owen", `{ repository(owner: "acme", name: "api") { labels(last: 1) { totalCount nodes { name isDefault } } } }`).
		want(t, `{"repository":{"labels":{"totalCount":14,"nodes":[{"name":"release","isDefault":false}]}}}`)
	f.ask("owen", `{ repository(owner: "acme", name: "fresh") { labels(first: 1, query: "bug") { totalCount } } }`).
		wantError(t, "NOT_IMPLEMENTED", `["repository","labels"]`, "not implemented: Repository.labels(query:)")
}
