# GraphQL error faults

GraphQL `errors` inside a 200, with partial `data`, including `RATE_LIMITED`; and a size rule that times out any query whose result exceeds N nodes, computed from the data returned.

Card 021 built the fault control plane ([faults](../../docs/faults.md)) this extends: a new effect is a `faultdomain.Effect`, its shape goes in `internal/github/faults`. Its `primary_rate_limit` already answers a token's GraphQL call with a whole-request 200 and a `RATE_LIMITED` error and no `data`; what is left here is errors beside partial data, and the size rule. The GraphQL timeout that is a 200 with "Something went wrong while executing your query. This may be the result of a timeout..." (believed) belongs here too.
