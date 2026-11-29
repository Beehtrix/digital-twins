# Conditional requests

GitHub sends `ETag` (weak, `W/"…"`), `Last-Modified` (on a single resource) and `Cache-Control` (`private, max-age=60, s-maxage=60` for an authenticated read) on its REST reads, and answers `If-None-Match` and `If-Modified-Since` with a 304 that doesn't count against the rate limit (docs; the headers are in every capture). Consumers such as octokit's throttling and caching plugins and many sync jobs rely on the 304. The twin sends none of these headers rather than invented ones, which the [fidelity replay](../../docs/fidelity.md) declares as "conditional requests are not modelled".

To model: an ETag that changes exactly when the representation does (a hash of the body and the viewer is enough), `Last-Modified` from the resource's `updated_at`, the `Cache-Control` values as captured (anonymous reads differ), and the 304. Record a 304 exchange first, and check whether GitHub's ETag changes on a read that changes nothing.
