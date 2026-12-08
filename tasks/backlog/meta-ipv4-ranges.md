# GET /meta's IPv4 ranges

Card 064 pinned `GET /meta`'s body from `org-users` 183 (`internal/github/rest/meta.json`). The capture library's redaction (`scripts/capture/redact.jq`) turns every IPv4 address into `<client ip>`, GitHub's ranges included, so the twin serves the documentation address `192.0.2.0` with each range's prefix length. The replay matches any address there, so fidelity can't see the gap, but a consumer that allow-lists GitHub's hooks or Actions ranges gets wrong ones.

Exempt `/meta`'s body from the IPv4 redaction (it holds GitHub's addresses, never the caller's), capture it again, and re-pin `meta.json` from it. `TestMetaIsPinnedFromTheCapture` then compares it byte for byte.
