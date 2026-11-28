# REST version cache toggle

An inconsistency toggle for unauthenticated REST: real GitHub caches responses per URL and ignores `X-GitHub-Api-Version` (it isn't in `Vary`), so whichever version filled the cache is served, even for an unknown version. Observed 2026-11-29; see "REST API versions" in [domain.md](../../docs/domain.md).
