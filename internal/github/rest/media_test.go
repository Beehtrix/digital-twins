package rest

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// Media types (media.go; docs/rest-pull-requests.md#media-types): each class
// of Accept, then the diff and patch of a pull request against the base
// world.

func TestNegotiate(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, op           string
		accept             []string
		param, unsupported string
	}{
		// The defaults, and types that aren't GitHub's.
		{"no Accept", opPullsGet, nil, "", ""},
		{"GitHub's JSON", "repos/get", []string{"application/vnd.github+json"}, "", ""},
		{"v3 JSON", "repos/get", []string{"application/vnd.github.v3+json"}, "", ""},
		{"v3", "repos/get", []string{"application/vnd.github.v3"}, "", ""},
		{"JSON", "repos/get", []string{"application/json"}, "", ""},
		{"anything", "repos/get", []string{"*/*"}, "", ""},
		{"a browser's", "repos/get", []string{"text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8"}, "", ""},
		{"upper case with a charset", "repos/get", []string{"Application/Vnd.GitHub+JSON; charset=utf-8"}, "", ""},
		// Previews: believed ignored.
		{"a preview", "repos/get", []string{"application/vnd.github.squirrel-girl-preview+json"}, "", ""},
		{"previews and the default", opPullsGet, []string{"application/vnd.github.antiope-preview+json, application/vnd.github.v3+json", "application/vnd.github.shadow-cat-preview"}, "", ""},
		// Served.
		{"gh's diff", opPullsGet, []string{"application/vnd.github.v3.diff"}, mediaDiff, ""},
		{"the diff", opPullsGet, []string{"application/vnd.github.diff"}, mediaDiff, ""},
		{"gh's patch", opPullsGet, []string{"application/vnd.github.v3.patch"}, mediaPatch, ""},
		{"the patch with a charset", opPullsGet, []string{"application/vnd.github.patch; charset=utf-8"}, mediaPatch, ""},
		{"the diff and the default", opPullsGet, []string{"application/vnd.github.v3.diff, application/json"}, mediaDiff, ""},
		{"a preview's diff", opPullsGet, []string{"application/vnd.github.shadow-cat-preview.diff"}, mediaDiff, ""},
		// Not implemented.
		{"raw", opPullsGet, []string{"application/vnd.github.raw+json"}, "", "application/vnd.github.raw+json"},
		{"full", "issues/get-comment", []string{"application/vnd.github.v3.full+json"}, "", "application/vnd.github.v3.full+json"},
		{"a diff of another operation", "repos/get", []string{"application/vnd.github.v3.diff"}, "", "application/vnd.github.v3.diff"},
		{"a commit's sha", "repos/get-commit", []string{"application/vnd.github.sha"}, "", "application/vnd.github.sha"},
		{"the diff and the patch", opPullsGet, []string{"application/vnd.github.v3.diff", "application/vnd.github.v3.patch"}, "", "application/vnd.github.v3.diff with application/vnd.github.v3.patch"},
		{"another API version", "repos/get", []string{"application/vnd.github.v4+json"}, "", "application/vnd.github.v4+json"},
		{"another format", "repos/get", []string{"application/vnd.github+xml"}, "", "application/vnd.github+xml"},
		{"too many parts", opPullsGet, []string{"application/vnd.github.v3.diff.patch"}, "", "application/vnd.github.v3.diff.patch"},
		{"not quite GitHub's", "repos/get", []string{"application/vnd.githubx"}, "", "application/vnd.githubx"},
	} {
		param, unsupported := negotiate(tc.accept, tc.op)
		if param != tc.param || unsupported != tc.unsupported {
			t.Errorf("%s: got %q, %q; want %q, %q", tc.name, param, unsupported, tc.param, tc.unsupported)
		}
	}
}

// accept is the Accept header pair for a media type.
func accept(media string) []string { return []string{"Accept", media} }

func TestMediaTypeNotImplemented(t *testing.T) {
	t.Parallel()
	f := newBase(t)
	for _, tc := range []struct{ path, media, op string }{
		{"/repos/acme/api/pulls/1", "application/vnd.github.raw+json", opPullsGet},
		{"/repos/acme/api", "application/vnd.github.v3.diff", "repos/get"},
		{"/repos/acme/api/issues/comments", "application/vnd.github.full+json", "issues/list-comments-for-repo"},
		{"/rate_limit", "application/vnd.github.v3.patch", "rate-limit/get"},
	} {
		r := f.get(alice, tc.path, accept(tc.media)...)
		if r.Status != http.StatusNotImplemented {
			t.Errorf("%s as %s: %d, want 501", tc.path, tc.media, r.Status)
			continue
		}
		body := r.object(t)
		if body["message"] != "not implemented: media type "+tc.media || body["operation"] != tc.op || body["status"] != "501" || body["documentation_url"] == "" {
			t.Errorf("%s as %s: %v", tc.path, tc.media, body)
		}
	}
	// A preview is the default JSON.
	r := f.get(alice, "/repos/acme/api", accept("application/vnd.github.mercy-preview+json")...)
	if r.Status != http.StatusOK || r.object(t)["full_name"] != "acme/api" {
		t.Errorf("preview: %d %s", r.Status, r.Raw)
	}
}

func TestPullDiff(t *testing.T) {
	t.Parallel()
	f := newBase(t)
	for _, n := range []string{"1", "3", "9"} {
		path := "/repos/acme/api/pulls/" + n
		js := f.get(alice, path)
		pull := js.object(t)
		r := f.get(alice, path, accept("application/vnd.github.v3.diff")...)
		if r.Status != http.StatusOK {
			t.Fatalf("#%s: %d %s", n, r.Status, r.Raw)
		}
		h := r.Header
		if h.Get("Content-Type") != "application/vnd.github.v3.diff; charset=utf-8" || h.Get("X-Github-Media-Type") != "github.v3; param=diff" {
			t.Errorf("#%s: headers %v", n, h)
		}
		if h.Get(omittedHeader) != "" || h.Get("ETag") == "" || h.Get("ETag") == js.Header.Get("ETag") || h.Get("Last-Modified") != js.Header.Get("Last-Modified") {
			t.Errorf("#%s: caching headers %v, JSON's %v", n, h, js.Header)
		}
		// The diff agrees with the pull request's counts.
		files := strings.Count(r.Raw, "\ndiff --git ") + strings.Count(r.Raw[:min(len(r.Raw), 11)], "diff --git ")
		added := len(regexp.MustCompile(`(?m)^\+([^+]|\+[^+]|\+\+[^ ]|$)`).FindAllString(r.Raw, -1))
		deleted := len(regexp.MustCompile(`(?m)^-([^-]|-[^-]|--[^ ]|$)`).FindAllString(r.Raw, -1))
		if files != num(t, pull, "changed_files") || added != num(t, pull, "additions") || deleted != num(t, pull, "deletions") {
			t.Errorf("#%s: diff has %d files +%d -%d, the pull request %v +%v -%v", n, files, added, deleted, pull["changed_files"], pull["additions"], pull["deletions"])
		}
		// A conditional request on the diff's ETag.
		if c := f.get(alice, path, "Accept", "application/vnd.github.v3.diff", ifNoneMatch, h.Get("ETag")); c.Status != http.StatusNotModified {
			t.Errorf("#%s: If-None-Match on the diff: %d", n, c.Status)
		}
	}
	// A pull request the viewer can't see is the same 404 as with JSON.
	missing := f.get(alice, "/repos/acme/api/pulls/999", accept("application/vnd.github.v3.diff")...)
	if missing.Status != http.StatusNotFound || missing.object(t)["message"] != "Not Found" {
		t.Errorf("missing: %d %s", missing.Status, missing.Raw)
	}
}

func TestPullPatch(t *testing.T) {
	t.Parallel()
	f := newBase(t)
	commits := f.get(alice, "/repos/acme/api/pulls/9/commits").list(t)
	r := f.get(alice, "/repos/acme/api/pulls/9", accept("application/vnd.github.v3.patch")...)
	if r.Status != http.StatusOK || r.Header.Get("Content-Type") != "application/vnd.github.v3.patch; charset=utf-8" || r.Header.Get("X-Github-Media-Type") != "github.v3; param=patch" {
		t.Fatalf("%d %v %s", r.Status, r.Header, r.Raw)
	}
	// One mail per commit, in the commit list's order, numbered of five.
	mails := regexp.MustCompile(`(?m)^From ([0-9a-f]{40}) Mon Sep 17 00:00:00 2001$`).FindAllStringSubmatch(r.Raw, -1)
	if len(mails) != len(commits) {
		t.Fatalf("%d mails for %d commits", len(mails), len(commits))
	}
	for i, m := range mails {
		if m[1] != commits[i]["sha"] {
			t.Errorf("mail %d is %s, commit %d %v", i+1, m[1], i+1, commits[i]["sha"])
		}
	}
	if !strings.Contains(r.Raw, "\nSubject: [PATCH 1/5] ") || !strings.Contains(r.Raw, "\nSubject: [PATCH 5/5] ") {
		t.Errorf("numbering:\n%s", r.Raw)
	}
}

// A binary file: the diff says it differs, as git does; the patch would be a
// GIT binary patch the twin can't write, so it is a 501.
func TestPullDiffAndPatchOfABinaryFile(t *testing.T) {
	t.Parallel()
	f := newBase(t)
	f.append(`{"actor":"alice","type":"commits_pushed","payload":{"repo":"acme/api","branch":"main","commits":[{"message":"Add notes","files":[{"path":"notes.txt","content":"one\ntwo\nthree\n"}]}]}}
{"actor":"alice","type":"commits_pushed","payload":{"repo":"acme/api","branch":"move-notes","from":"main","commits":[{"message":"Move the notes","files":[{"path":"notes.txt","delete":true},{"path":"docs/notes.txt","content":"one\ntwo\nthree\n"},{"path":"logo.png","content_base64":"iVBORw0KGgoAAAAA"}]}]}}
{"actor":"alice","type":"pr_opened","payload":{"repo":"acme/api","title":"Move the notes","base":"main","head":"move-notes"}}`)
	r := f.get(alice, "/repos/acme/api/pulls/13", accept("application/vnd.github.diff")...)
	want := "diff --git a/notes.txt b/docs/notes.txt\nsimilarity index 100%\nrename from notes.txt\nrename to docs/notes.txt\n" +
		"diff --git a/logo.png b/logo.png\nnew file mode 100644\nindex 0000000..c9576d5\nBinary files /dev/null and b/logo.png differ\n"
	if r.Status != http.StatusOK || r.Raw != want {
		t.Errorf("diff: %d\n%s\nwant\n%s", r.Status, r.Raw, want)
	}
	p := f.get(alice, "/repos/acme/api/pulls/13", accept("application/vnd.github.patch")...)
	if p.Status != http.StatusNotImplemented || p.object(t)["message"] != "not implemented: the patch of a commit that changes a binary file" {
		t.Errorf("patch: %d %s", p.Status, p.Raw)
	}
}
