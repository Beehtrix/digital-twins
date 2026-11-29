# Record the REST organisation observations

Needs test org: yes. It is recording against GitHub.

Turn the REST behaviour card 011 observed by hand (docs/domain.md, "REST lists (observed, not yet a recording)") into recordings against the test org, and replace the believed rules.

Believed and worth recording first: the App's bot on every route (needs the narrower App in [github-app-auth](github-app-auth.md)); a read-only member's 404 on a private repository's collaborators (is it `private`, or `read`, that does it); the `/installation/repositories` body for an installation token; an outside collaborator on `private-collab` (`charlie` is flagged, so `bravo` temporarily removed); `type=member` for a user; ordering of `/user/memberships/orgs`, `/user/orgs` and `/installation/repositories` with more than one row; a page beyond 100 rows (needs more than the test org's four repositories, so a generated test org or `random-world-generator`).
