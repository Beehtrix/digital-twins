# Record the REST organisation observations

Needs test org: yes. It is recording against GitHub.

Turn the REST behaviour card 011 observed by hand (docs/domain.md, "REST lists (observed, not yet a recording)") into recordings against the test org, and replace the believed rules.

Believed and worth recording first: the App's bot on every route (needs the narrower App in [github-app-auth](github-app-auth.md)); whether a read-only member's 404 on a private repository's collaborators is `private` or `read` (`org-reads` captured the private case only); the `/installation/repositories` body for an installation token; an outside collaborator who isn't also a pending org invitee (`org-reads` used the flagged `charlie`); ordering of `/user/memberships/orgs`, `/user/orgs` and `/installation/repositories` with more than one row; a page beyond 100 rows (needs more than the test org's four repositories, so a generated test org or `random-world-generator`).
