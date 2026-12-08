# Hovercard extras

Card 067 serves `GET /users/{username}/hovercard` for what `org-users` captured (no subject, and an organisation subject) and a repository subject believed from the docs. It answers 501 for the rest: `issue` and `pull_request` subjects, a user in more than one organisation the viewer may see (GitHub's sentence for several wasn't captured), and an organisation's login. Other contexts GitHub is known to give (a location, "Committed to this repository", "Opened this pull request") aren't modelled.

A capture to settle it: the hovercard for a user in two organisations, for an account older than a month, with each `subject_type` (organization, repository, issue, pull_request) for a subject the user owns, opened or committed to and one they didn't, and for an organisation's login.
