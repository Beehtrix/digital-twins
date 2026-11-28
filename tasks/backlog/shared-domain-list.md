# Shared domain list

> The story builder (`story.DefaultDomains`) and the twin (`twin.domains`) each list the event-log domains, and card 017 must add the pull request domain to both.

One exported function, in a package both can import without pulling in the projection and SQLite (for example an `internal/domains` package returning `[]eventlog.Domain`), would make the two lists one. Until then a story that uses a domain the twin lacks (or the reverse) is caught only when the seed is loaded into the twin, which the base world's tests do.
