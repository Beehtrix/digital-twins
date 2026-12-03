# Capture requests with numbers that are not IDs

The normaliser turns a number in a request into a database-ID placeholder when it equals an ID seen earlier in the capture, and the replay then can't bind it for the twin (an `unbound` divergence). `org-users` (card 049) used `per_page=1`, `per_page=3`, `organization-roles/1`, `/user/1`, `/user/keys/1` and `/users?per_page=3`, whose answers hold the database IDs 1 to 3 (GitHub's first users), so 82 steps are declared under "a small number in a capture's request is also a database ID".

Either re-capture those steps with values that are no ID (`per_page=7`, a role id of 987654321; the global lists `GET /users` and `GET /organizations` can't be replayed whatever the number, since they are GitHub-wide, and should be read with `since` past the test org's IDs), or make the normaliser leave query parameters named `per_page`, `page` and `since` alone. The second is better: query parameters like these are never IDs.
