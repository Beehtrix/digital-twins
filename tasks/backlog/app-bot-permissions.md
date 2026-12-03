# App bot permissions

`orgdomain.Domain.Permission` gives an App's bot a coarse level on repositories in its installation (write if any installation permission is write or admin, else read). Model per-resource installation permissions (`pull_requests`, `contents`, `issues`, `metadata`) properly, from the narrower App in the github-app-auth card, so the PR domain can say which causes a bot may perform.

The App's membership reads are believed too: the agreement tests accept `GET /orgs/{org}/memberships/{user}` answering the base world's App as it answers a member (404 for a non-member, not 403), because the App has the `members` permission (`mayReadMemberships`, card 061). Capture it with the writer App (card 048).
