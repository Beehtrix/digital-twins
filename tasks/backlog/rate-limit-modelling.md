# Rate limit modelling

Rate limit headers on every response, the GraphQL `rateLimit` field and query cost, and optionally a real request budget that runs out.

The [fidelity replay](../../docs/fidelity.md) declares the sends-no-headers half as "rate limits are not modelled": every `X-RateLimit-*` header is missing on every step.
