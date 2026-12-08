# GraphQL legacy node IDs

`node(id:)` and `nodes(ids:)` should accept the legacy format (`MDEwOlJlcG9zaXRvcnkx...`, the base64 of `010:Repository1`): GitHub resolves it to the same object, returns the new ID in `id`, and adds a warning to the response (observed 2026-11-29):

```json
"extensions": { "warnings": [ { "type": "DEPRECATION", "message": "The id MDEw... is deprecated. Update your cache to use the next_global_id from the data payload.", "data": { "legacy_global_id": "MDEw...", "next_global_id": "R_kgDOV_KiMQ" }, "link": "https://docs.github.com" } ] }
```

Card 010 answers "not found" for them. Needs: the legacy prefixes for user (`04:User`), organisation (`012:Organization`), repository (`010:Repository`) and bot (`03:Bot`, believed); one warning per legacy ID in `extensions.warnings` (gqlgen's `RegisterExtension` replaces a key, so a per-request collector is needed); and the ID the legacy form maps to for a type whose new ID prefix differs. Also observed: an ID with the wrong type prefix and an ID in the other space (`R_` plus an organisation's ID) resolve in GitHub's own ID spaces, which the twin doesn't share.

Commits too (the scopes capture, 2026-12-01): REST's `pulls/list-commits` gave the lab's commit dated 2020-01-02 the legacy `MDY6Q29tbWl0...` (`06:Commit<repo id>:<sha>`) and its 2026 commits next-generation `C_kwDO...` IDs, in one repository. The git commits API answered the same for commits dated 2020 and 2021. So which format a commit gets seems to depend on its date, with a cutoff somewhere between 2021 and 2026; the twin gives every commit the new format, and the replay declares the difference. Finding the cutoff needs commits with dates between those (writes in `sandbox-a`).

Accounts too (org-users, card 065): `GET /organizations` lists GitHub's first organisations (IDs 81 to 3428) with legacy node IDs (`MDEyOk9yZ2FuaXphdGlvbjgx`, `012:Organization81`), as mojombo (user 1) has `MDQ6VXNlcjE=`. The lab tells them with new-format IDs, and the recording can't be matched anyway: the normaliser replaced small database IDs it knew inside those strings (`MDEyOk9yZ{{id:54}}FuaXphdGlvbjgx`). Matching them needs the normaliser to leave a legacy ID's insides alone (a new recording version) and the twin to give accounts created before a cutoff the legacy format.
