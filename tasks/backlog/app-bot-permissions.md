# App bot permissions

`orgdomain.Domain.Permission` gives an App's bot a coarse level on repositories in its installation (write if any installation permission is write or admin, else read). Model per-resource installation permissions (`pull_requests`, `contents`, `issues`, `metadata`) properly, from the narrower App in the github-app-auth card, so the PR domain can say which causes a bot may perform.
