# HEAD on REST routes

GitHub's REST API answers `HEAD` on its `GET` routes (believed: HTTP's rule, and what clients that probe a URL rely on). The twin's route table has only the methods in GitHub's description, so `HEAD` is a 404 on every route.

- Route `HEAD` to the `GET` operation, answer with its status and headers and no body, and spend the budget as the `GET` would (or not: record it).
- `scripts/capture/root.sh` records `HEAD /` for each persona and a bad token (card 044), which shows the headers and the cost for one route.
- The fidelity replay counts any method but `GET` as a write and skips it, so a recorded `HEAD` needs the replay to treat it as a read.
