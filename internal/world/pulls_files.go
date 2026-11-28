package world

import (
	"fmt"
	"strings"
)

// The files the pull requests change: small, real-looking Go and Markdown, so
// the patches and review comments of the base world read like a project.
// Each pull request's story starts from what main holds then (docs/base-world.md).

const scaffoldPaginate = `package api

// Page returns the slice of items for a 1-based page.
func Page[T any](items []T, page, perPage int) []T {
	start := page * perPage
	if start > len(items) {
		return nil
	}
	end := start + perPage
	if end > len(items) {
		end = len(items)
	}
	return items[start:end]
}
`

const scaffoldConfig = `package api

import "os"

// Config is the service configuration.
type Config struct {
	Addr string
}

// LoadConfig reads the configuration from the environment.
func LoadConfig() Config {
	return Config{Addr: os.Getenv("ADDR")}
}
`

const scaffoldHandlers = `package api

import (
	"encoding/json"
	"net/http"
)

// ListUsers writes the users as JSON.
func ListUsers(w http.ResponseWriter, r *http.Request) {
	users := []string{"alice", "bob"}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(users); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
`

const scaffoldRoutes = `package api

import "net/http"

// Routes returns the service's routes.
func Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/users", ListUsers)
	mux.HandleFunc("/v1/legacy", ListUsers)
	return mux
}
`

// scaffoldReadme has a typo, which api#8 fixes.
const scaffoldReadme = "# api\n\nThe public API\n\n## Rnuning\n\n    ADDR=:8080 go run ./cmd/api\n"

const healthGo = `package api

import "net/http"

// Health reports that the service is up.
func Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}
`

const paginateTest = `package api

import "testing"

func TestPageStartsAtOne(t *testing.T) {
	items := []int{1, 2, 3, 4, 5}
	if got := Page(items, 1, 2); len(got) != 2 || got[0] != 1 {
		t.Fatalf("page 1 = %v", got)
	}
	if got := Page(items, 3, 2); len(got) != 1 || got[0] != 5 {
		t.Fatalf("page 3 = %v", got)
	}
}
`

const configV1 = `package api

import (
	"encoding/json"
	"os"
)

// Config is the service configuration.
type Config struct {
	Addr    string ` + "`json:\"addr\"`" + `
	Timeout int    ` + "`json:\"timeout\"`" + `
}

// LoadConfig reads the file named by CONFIG, or returns the defaults.
func LoadConfig() (Config, error) {
	cfg := Config{Addr: ":8080", Timeout: 30}
	path := os.Getenv("CONFIG")
	if path == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	return cfg, json.Unmarshal(data, &cfg)
}
`

const configTest = `package api

import "testing"

func TestLoadConfigDefaults(t *testing.T) {
	t.Setenv("CONFIG", "")
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8080" {
		t.Errorf("addr = %q", cfg.Addr)
	}
	if cfg.Timeout != 30 {
		t.Errorf("timeout = %d", cfg.Timeout)
	}
}
`

// requestLog is the middleware of "Add request logging".
const requestLog = `package api

import (
	"log"
	"net/http"
	"time"
)

// Logged logs each request and how long it took.
func Logged(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
`

const handlersRefactored = `package api

import (
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// ListUsers writes the users as JSON.
func ListUsers(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, []string{"alice", "bob"})
}

// GetUser writes one user as JSON.
func GetUser(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{"login": r.PathValue("login")})
}
`

const openAPI = `openapi: 3.0.3
info:
  title: Acme API
  version: 1.1.0
paths:
  /v1/users:
    get:
      summary: List users
      responses:
        "200":
          description: The users
  /healthz:
    get:
      summary: Health check
      responses:
        "200":
          description: The service is up
`

// lineOf is the 1-based number of the first line of content that contains
// needle. A story names a line by its text, so editing a file's text doesn't
// leave a comment on the wrong line. It panics if there is none, which the
// base world's tests catch the first time they run.
func lineOf(content, needle string) int {
	for i, line := range strings.Split(content, "\n") {
		if strings.Contains(line, needle) {
			return i + 1
		}
	}
	panic(fmt.Sprintf("world: no line containing %q", needle))
}

// replace returns content with the first old replaced by new, and panics if
// old is not there.
func replace(content, old, replacement string) string {
	if !strings.Contains(content, old) {
		panic(fmt.Sprintf("world: %q is not in the file", old))
	}
	return strings.Replace(content, old, replacement, 1)
}
