# GraphQL error columns on later lines

`org-users` (card 049) sent multi-line queries and got `INSUFFICIENT_SCOPES` errors whose `locations` differ from the twin's: for `pendingMembers` on the fifth line GitHub said `{"line": 5, "column": 420}`, the twin `{"line": 5, "column": 3}`. The first error (line 2, column 3) matched. 420 is not the column on that line (the field starts at column 3): it looks like an offset into the query's text, counted from a later line on. Six steps of `org-users`, declared as "GitHub's GraphQL error column on a later line of a query counts from the start of the query".

To do: a capture that puts one gated field on each of several lines of a query (and a second error on the same line), so the rule is read off real answers rather than guessed. Then make the error locations follow it, for `INSUFFICIENT_SCOPES` and the validation errors alike (`validation` is single-line, so it never showed).
