package rest

import (
	"errors"
	"net/http"
	"slices"
	"strings"
)

// Media types: what a REST request asks for in Accept
// (docs/rest-pull-requests.md#media-types). GitHub serves the default JSON
// for its default types, and for some operations other representations
// chosen by a "param" in its own media type, application/vnd.github.v3.diff
// say. The twin parses Accept on every request it serves: the default is
// served as before, a param the twin implements for the operation is
// served, and any other GitHub media type is the twin's 501, so a consumer
// never gets JSON it didn't ask for.

// errTextBody is what an operation returns after putting a text
// representation (a pull request's diff or patch) on the exchange: the
// generated server can only write JSON, so apiError writes it instead.
var errTextBody = errors.New("text representation")

// opPullsGet is GET /repos/{owner}/{repo}/pulls/{pull_number}.
const opPullsGet = "pulls/get"

// mediaParams are the params the twin serves for an operation.
func mediaParams(opID string) []string {
	if opID == opPullsGet {
		return []string{mediaDiff, mediaPatch}
	}
	return nil
}

// The params the twin serves.
const (
	mediaDiff  = "diff"
	mediaPatch = "patch"
)

// githubMedia is the prefix of GitHub's own media types.
const githubMedia = "application/vnd.github"

// negotiate reads a request's Accept headers for an operation and returns
// the param asked for, "" for the default JSON. Each media range is read
// without its parameters (charset, q):
//
//   - Anything that isn't one of GitHub's media types (application/json,
//     */*, text/html) asks for nothing, and so does an Accept with none: the
//     default (believed for types other than GitHub's documented defaults).
//   - application/vnd.github+json, application/vnd.github.v3+json and
//     application/vnd.github.v3 are the default.
//   - A preview, application/vnd.github.<name>-preview, is believed to be
//     ignored by GitHub now that previews have graduated, so it is the
//     default too (gh still sends some); a param after it still counts.
//   - application/vnd.github[.v3].<param>[+json] asks for the param.
//
// One param the operation serves is served. Anything else (a param it
// doesn't serve, two params, another API version, a format other than
// json, a type the twin can't read) is unsupported: the media type to name
// in the twin's 501.
func negotiate(accept []string, opID string) (param, unsupported string) {
	named := ""
	for _, value := range accept {
		for raw := range strings.SplitSeq(value, ",") {
			raw, _, _ = strings.Cut(raw, ";")
			raw = strings.TrimSpace(raw)
			p, ok := mediaParam(strings.ToLower(raw))
			switch {
			case !ok:
				return "", raw
			case p == "":
			case param != "" && p != param:
				return "", named + " with " + raw
			default:
				param, named = p, raw
			}
		}
	}
	if param == "" || slices.Contains(mediaParams(opID), param) {
		return param, ""
	}
	return "", named
}

// mediaParam is the param a media range asks for: "" for the default or a
// type that isn't GitHub's, and false for one of GitHub's the twin can't
// read.
func mediaParam(t string) (string, bool) {
	rest, ok := strings.CutPrefix(t, githubMedia)
	if !ok {
		return "", true
	}
	if i := strings.LastIndexByte(rest, '+'); i >= 0 {
		if rest[i+1:] != "json" {
			return "", false
		}
		rest = rest[:i]
	}
	if rest == "" {
		return "", true
	}
	parts := strings.Split(strings.TrimPrefix(rest, "."), ".")
	if !strings.HasPrefix(rest, ".") || len(parts) > 2 {
		return "", false
	}
	if version := parts[0]; version == "v3" || strings.HasSuffix(version, "-preview") {
		parts = parts[1:]
	} else if isAPIVersion(version) {
		return "", false
	}
	switch {
	case len(parts) == 0:
		return "", true
	case len(parts) > 1 || parts[0] == "":
		return "", false
	}
	return parts[0], true
}

// isAPIVersion says whether a media type's part names an API version (v4,
// say), which REST doesn't serve.
func isAPIVersion(s string) bool {
	if len(s) < 2 || s[0] != 'v' {
		return false
	}
	for _, c := range s[1:] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// writeMediaNotImplemented is the twin's 501 for a media type: the
// operation's not-implemented body, naming the media type.
func writeMediaNotImplemented(w http.ResponseWriter, op operation, media string) {
	writeJSON(w, http.StatusNotImplemented, errorBody{
		Message:          "not implemented: media type " + media,
		DocumentationURL: op.docs,
		Operation:        op.id,
		Status:           "501",
	})
}

// textBody is a text representation an operation answers with.
type textBody struct {
	param string
	body  string
}

// write sends it as GitHub does (observed on cli/cli's pull requests,
// 2026-12-02): Content-Type application/vnd.github.v3.<param> in UTF-8, and
// X-GitHub-Media-Type naming the param. The caching headers are added after,
// as for JSON (conditional.go).
func (b *textBody) write(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/vnd.github.v3."+b.param+"; charset=utf-8")
	w.Header().Set("X-Github-Media-Type", "github.v3; param="+b.param)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.body))
}
