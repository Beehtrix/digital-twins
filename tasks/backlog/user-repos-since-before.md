# GET /user/repos since and before

`GET /user/repos` answers 501 for `since` and `before`. On GitHub they aren't ignored, but the capture shows no time rule (card 036, `captures/20261202T041114Z-org-reads` steps 41 to 45): with either, whatever the value (a timestamp before or after every repository, `2030-01-01T00:00:00Z`, or `nope`), alpha's list was `private-collab` alone, the one repository alpha reaches only through the organisation's base permission. Without them it was all four, the three with direct grants too (`captures/20261201T131250Z-scopes`).

To settle it, capture with a viewer who owns repositories and one who reaches repositories only by direct grants, with `since` and `before` on either side of the repositories' `updated_at` and `pushed_at`, and with `affiliation` alongside: does `since` drop the owner and collaborator affiliations, or compare a time GitHub keeps per grant?
