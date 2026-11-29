# Redactions applied to every capture before it is saved (docs/raw-captures.md).
# They remove what identifies the machine that captured, nothing GitHub-shaped:
# - IPv4 addresses in any string (the anonymous rate-limit message names the
#   caller's IP) become <client ip>;
# - x-github-edge-region (the edge nearest the caller) becomes <redacted>.
walk(if type == "string" then gsub("\\b(?:[0-9]{1,3}\\.){3}[0-9]{1,3}\\b"; "<client ip>") else . end)
| if .kind == "exchange" then
    .response.headers |= map(if .[0] == "x-github-edge-region" then [.[0], "<redacted>"] else . end)
  else . end
