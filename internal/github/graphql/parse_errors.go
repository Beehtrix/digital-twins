package graphql

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"github.com/vektah/gqlparser/v2/lexer"
)

// GitHub parses with graphql-ruby, which words a parse error by the token it
// expected and the one it found, in its own token names, with the location
// in the message too (captured, validation 002 and 004):
//
//	Expected NAME, actual: (none) ("") at [1, 31]
//	Expected one of SCHEMA, SCALAR, TYPE, ENUM, INPUT, UNION, INTERFACE, actual: RCURLY ("}") at [1, 34]
//
// The error has only a message and locations. gqlparser finds the same
// errors at the same token; parseError rewords the two kinds it words as
// "Expected X, found Y" and "Unexpected Y" (believed for other tokens than
// the two captured, from graphql-ruby's token names). Any other parse error,
// such as a lexer's, keeps gqlparser's words with GitHub's location suffix.

// definitionKeywords is what graphql-ruby expects at the start of a
// definition that isn't an operation or a fragment.
const definitionKeywords = "SCHEMA, SCALAR, TYPE, ENUM, INPUT, UNION, INTERFACE"

// rubyPunctuation names gqlparser's punctuators as graphql-ruby's lexer does.
var rubyPunctuation = map[lexer.Type]string{ //nolint:gochecknoglobals // a constant table
	lexer.Bang: "BANG", lexer.Dollar: "VAR_SIGN", lexer.Amp: "AMP", lexer.ParenL: "LPAREN",
	lexer.ParenR: "RPAREN", lexer.Spread: "ELLIPSIS", lexer.Colon: "COLON", lexer.Equals: "EQUALS",
	lexer.At: "DIR_SIGN", lexer.BracketL: "LBRACKET", lexer.BracketR: "RBRACKET",
	lexer.BraceL: "LCURLY", lexer.BraceR: "RCURLY", lexer.Pipe: "PIPE",
	lexer.Name: "NAME", lexer.Int: "INT", lexer.Float: "FLOAT", lexer.String: "STRING", lexer.BlockString: "STRING",
}

// rubyKeywords are the names graphql-ruby's lexer gives a token of their own.
var rubyKeywords = []string{ //nolint:gochecknoglobals // a constant list
	"on", "fragment", "true", "false", "null", "query", "mutation", "subscription", "schema",
	"scalar", "type", "extend", "implements", "interface", "union", "enum", "input", "directive", "repeatable",
}

// parseError turns gqlparser's parse error into GitHub's.
func parseError(src *ast.Source, err error) *gqlerror.Error {
	var ge *gqlerror.Error
	if !errors.As(err, &ge) || len(ge.Locations) == 0 {
		return bodyError(err.Error())
	}
	toks := lexTokens(src)
	loc := ge.Locations[0]
	i := slices.IndexFunc(toks, func(t lexer.Token) bool { return t.Pos.Line == loc.Line && t.Pos.Column == loc.Column })
	var tok lexer.Token
	if i < 0 || toks[i].Kind == lexer.EOF {
		tok = lexer.Token{Kind: lexer.EOF}
		loc = lastToken(toks)
	} else {
		tok = toks[i]
	}
	actual := fmt.Sprintf("actual: %s (%s)", rubyTokenName(tok), rubyInspect(rubyTokenValue(tok)))
	var message string
	switch {
	case strings.HasPrefix(ge.Message, "Expected ") && strings.Contains(ge.Message, ", found "):
		want, _, _ := strings.Cut(strings.TrimPrefix(ge.Message, "Expected "), ", found ")
		message = fmt.Sprintf("Expected %s, %s", rubyExpected(want), actual)
	case strings.HasPrefix(ge.Message, "Unexpected ") && i >= 0 && atDefinition(toks[:i]):
		message = fmt.Sprintf("Expected one of %s, %s", definitionKeywords, actual)
	default:
		message = ge.Message
	}
	return &gqlerror.Error{
		Err:       ErrInvalidQuery,
		Message:   fmt.Sprintf("%s at [%d, %d]", message, loc.Line, loc.Column),
		Locations: []gqlerror.Location{loc},
	}
}

// lexTokens lexes the source as far as it lexes, leaving out comments, ending
// with an EOF token if it gets there.
func lexTokens(src *ast.Source) []lexer.Token {
	lx := lexer.New(src)
	var toks []lexer.Token
	for {
		tok, err := lx.ReadToken()
		if err != nil {
			return toks
		}
		if tok.Kind == lexer.Comment {
			continue
		}
		toks = append(toks, tok)
		if tok.Kind == lexer.EOF {
			return toks
		}
	}
}

// lastToken is where graphql-ruby places an error at the end of the
// document: at the start of the last token, whatever follows it (captured:
// "{ login }" ends at the "}", validation 002; "{ login " at "login", reads
// 061).
func lastToken(toks []lexer.Token) gqlerror.Location {
	loc := gqlerror.Location{Line: 1, Column: 1}
	for _, t := range toks {
		if t.Kind != lexer.EOF {
			loc = gqlerror.Location{Line: t.Pos.Line, Column: t.Pos.Column}
		}
	}
	return loc
}

// atDefinition says whether the token after these is where a definition
// starts: every bracket opened before it has been closed.
func atDefinition(before []lexer.Token) bool {
	depth := 0
	for _, t := range before {
		switch t.Kind { //nolint:exhaustive // only brackets count (default)
		case lexer.BraceL, lexer.ParenL, lexer.BracketL:
			depth++
		case lexer.BraceR, lexer.ParenR, lexer.BracketR:
			depth--
		default:
		}
	}
	return depth <= 0
}

// rubyExpected names what gqlparser expected as graphql-ruby does: a token
// kind ("Name", "{") or a keyword in quotes ("on").
func rubyExpected(want string) string {
	if strings.HasPrefix(want, `"`) {
		return strings.ToUpper(strings.Trim(want, `"`))
	}
	for kind, name := range rubyPunctuation {
		if kind.String() == want {
			return name
		}
	}
	return want
}

func rubyTokenName(t lexer.Token) string {
	if t.Kind == lexer.EOF {
		return "(none)"
	}
	if t.Kind == lexer.Name && slices.Contains(rubyKeywords, t.Value) {
		return strings.ToUpper(t.Value)
	}
	if name, ok := rubyPunctuation[t.Kind]; ok {
		return name
	}
	return t.Kind.Name()
}

func rubyTokenValue(t lexer.Token) string {
	switch t.Kind { //nolint:exhaustive // the rest are punctuators, named by their kind (default)
	case lexer.EOF:
		return ""
	case lexer.Name, lexer.Int, lexer.Float, lexer.String, lexer.BlockString:
		return t.Value
	default:
		return t.Kind.String()
	}
}
