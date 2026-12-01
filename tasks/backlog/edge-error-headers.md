# Headers of GitHub's edge errors

Some responses come from GitHub's edge before the API sees the request, and carry other headers than the API's constants the twin sends on everything (captured in `reads`):

- bad credentials (401) and unknown routes (404): a shorter `Access-Control-Expose-Headers` list;
- anonymous GraphQL (403): served by Varnish, with `X-XSS-Protection: 1; mode=block` and `style-src 'unsafe-inline'` in the CSP;
- anonymous `GET /rate_limit`: served by fasthttp.

Declared in the [fidelity replay](../../docs/fidelity.md) ("some errors come from GitHub's edge, with its headers"), for those steps only. Low value for consumers; the Varnish 403 is the anonymous GraphQL rate-limit answer, and the fasthttp `/rate_limit` the anonymous budget ([rate limits](../../docs/rate-limits.md)).
