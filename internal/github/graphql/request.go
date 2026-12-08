package graphql

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	gqlgen "github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

// ErrInvalidQuery is wrapped by every error the twin gives, in GitHub's
// words, for a request that doesn't run: a body GitHub can't read, a query
// that doesn't parse or validate, or variables that don't coerce
// (validate.go).
var ErrInvalidQuery = errors.New("invalid query")

// errParse is a query that doesn't parse (parseError), as ErrInvalidQuery:
// its location keeps gqlparser's line and column (githubLocations).
var errParse = fmt.Errorf("%w: parse", ErrInvalidQuery)

// The bodies GitHub can't read as a GraphQL request at all. Each gets a
// REST-shaped 400 (captured, captures/20261202T041348Z-validation 084 and
// 089): see badBodyMessage.
var (
	errBodyNotJSON   = errors.New("body is not JSON")
	errBodyNotObject = errors.New("body is not a JSON object")
)

// badBodyMessage is GitHub's message for a body readParams refused.
func badBodyMessage(err error) string {
	if errors.Is(err, errBodyNotObject) {
		return "Body should be a JSON object"
	}
	return "Problems parsing JSON"
}

// The messages, with no locations, for a body that is a JSON object but not
// a request GitHub can run (captured, validation 006 and 085 to 087).
const (
	msgNoQuery       = "A query attribute must be specified and must be a string."
	msgBadVariables  = "Failed to parse variables"
	msgNeedOperation = "An operation name is required"
	msgNoOperation   = "No operation named %q"
)

// readParams reads a POST body as GitHub does. A body that isn't JSON, or
// isn't a JSON object, is an error (a REST-shaped 400). A JSON object
// without a query string, or with variables that aren't an object, gets a
// GraphQL error in errs (with HTTP 200).
//
// Captured: "not json", [...], {}, {"query": 5}, {"query": ""} and
// {"variables": "x"}. Believed: a blank query is no query; variables that
// are a string are parsed as JSON (as Rails GraphQL controllers commonly do,
// which the message suggests), "" and null mean none, and any other type
// fails to parse; an operationName that isn't a string is a body that
// doesn't parse, as before.
func readParams(body io.Reader) (params gqlgen.RawParams, errs gqlerror.List, err error) {
	raw, err := io.ReadAll(body)
	if err != nil {
		return params, nil, fmt.Errorf("%w: %w", errBodyNotJSON, err)
	}
	var whole json.RawMessage
	if err := json.Unmarshal(raw, &whole); err != nil {
		return params, nil, fmt.Errorf("%w: %w", errBodyNotJSON, err)
	}
	if !bytes.HasPrefix(bytes.TrimSpace(whole), []byte("{")) {
		return params, nil, errBodyNotObject
	}
	var b struct {
		Query         json.RawMessage `json:"query"`
		Variables     json.RawMessage `json:"variables"`
		OperationName *string         `json:"operationName"`
		Extensions    map[string]any  `json:"extensions"`
	}
	if err := decodeNumbers(whole, &b); err != nil {
		return params, nil, err
	}
	if b.OperationName != nil {
		params.OperationName = *b.OperationName
	}
	params.Extensions = b.Extensions
	if err := json.Unmarshal(b.Query, &params.Query); err != nil || strings.TrimSpace(params.Query) == "" {
		return params, gqlerror.List{bodyError(msgNoQuery)}, nil
	}
	vars, ok := parseVariables(b.Variables)
	if !ok {
		return params, gqlerror.List{bodyError(msgBadVariables)}, nil
	}
	params.Variables = vars
	return params, nil, nil
}

// parseVariables reads the variables member: absent, null, an object, or a
// string holding a JSON object.
func parseVariables(raw json.RawMessage) (map[string]any, bool) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil, true
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, false
		}
		if strings.TrimSpace(s) == "" {
			return nil, true
		}
		raw = []byte(s)
	}
	var vars map[string]any
	if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) || decodeNumbers(raw, &vars) != nil {
		return nil, false
	}
	return vars, true
}

// decodeNumbers decodes JSON keeping numbers as json.Number, as gqlgen's own
// transport does: decoded as float64, an Int variable ($number: Int!) fails
// to coerce.
func decodeNumbers(raw []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%w: %w", errBodyNotJSON, err)
	}
	return nil
}

// bodyError is an error about the request as a whole: a message alone, with
// no locations, path or extensions.
func bodyError(message string) *gqlerror.Error {
	return &gqlerror.Error{Err: ErrInvalidQuery, Message: message}
}
