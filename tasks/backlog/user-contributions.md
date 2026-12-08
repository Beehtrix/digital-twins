# A user's contributions

Card 083 served `User.repositoriesContributedTo` and `topRepositories` on a believed stand-in: the repositories a user was given a direct grant on (and their own), because the twin counts no contributions ([GraphQL organisation: accounts](../../docs/graphql-organisation.md#accounts)). `contributionTypes` and `since` are "not implemented" for that reason, and `anyPinnableItems` uses the same rule.

GitHub's rule is contributions in the last year: commits on the default branch (attributed by email), issues and pull requests opened, reviews submitted, and repositories created, with the user's own repositories left out unless `includeUserRepositories`. The pull request domain already has pull requests and reviews; commits and issues come with milestones 2 to 4. Once they are modelled, count them, rank `topRepositories` by them, honour both arguments, and record a few against the test org to settle the window and the order.
