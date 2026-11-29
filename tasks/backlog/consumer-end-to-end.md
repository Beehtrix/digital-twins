# Consumer end to end

Needs test org: only for the second half (the same assertions against the test org).

Run a real consumer's GitHub sync against the twin (over HTTP, no imports) and assert outcomes: nothing lost or duplicated, windows and backfills correct, resumes from the right point. Later, the same assertions against the test org.
