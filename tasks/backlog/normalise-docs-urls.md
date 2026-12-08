# Normalise documentation URLs as text

The fidelity normaliser replaces known database IDs wherever they appear in a string. GitHub's search 422 without `q` links `https://docs.github.com/v3/search` (captured: `org-users` 182 and its seven repeats), and `org-users`' `GET /users?per_page=3` gives `since=3`, GitHub's account 3, so the recorded URL is `https://docs.github.com/v{{id:55}}/search`, and the replay binds `{{id:55}}` to that account's twin ID, not 3. Card 071 declares it (`causeDocsVersionID`).

Leaving `documentation_url` values (and any `https://docs.github.com/...` string) unnormalised would remove the declaration. It changes the recordings, so it bumps `RecordingVersion`: regenerate them all.
