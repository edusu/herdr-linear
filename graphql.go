package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

// writesGraphQL says whether a GraphQL document has a mutation or a
// subscription in it. It only looks outside braces, parentheses, strings and
// comments, where the operation keywords are, so a field or an argument named
// "mutation" isn't one. An operation named so is: refusing that is the safe
// mistake.
func writesGraphQL(doc string) bool {
	depth := 0
	for i := 0; i < len(doc); {
		switch c := doc[i]; {
		case c == '#':
			for i < len(doc) && doc[i] != '\n' {
				i++
			}
		case strings.HasPrefix(doc[i:], `"""`):
			end := strings.Index(doc[i+3:], `"""`)
			if end < 0 {
				return true // unterminated: not ours to judge
			}
			i += end + 6
		case c == '"':
			for i++; i < len(doc) && doc[i] != '"'; i++ {
				if doc[i] == '\\' {
					i++
				}
			}
			i++
		case c == '{' || c == '(':
			depth++
			i++
		case c == '}' || c == ')':
			depth--
			i++
		case isNameByte(c):
			j := i
			for j < len(doc) && isNameByte(doc[j]) {
				j++
			}
			if w := doc[i:j]; depth == 0 && (w == "mutation" || w == "subscription") {
				return true
			}
			i = j
		default:
			i++
		}
	}
	return false
}

func isNameByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// appGraphQL runs a request's own GraphQL document as the signed-in person.
// A mutation needs "write": true, so a read can't change anything by mistake.
func appGraphQL(ctx context.Context, c *linearClient, req appRequest) (any, error) {
	if strings.TrimSpace(req.Query) == "" {
		return nil, errors.New("graphql needs a query")
	}
	if !req.Write && writesGraphQL(req.Query) {
		return nil, errors.New(`that changes Linear: send "write": true to run it`)
	}
	var data json.RawMessage
	if err := c.query(ctx, req.Query, req.Variables, &data); err != nil {
		return nil, err
	}
	return map[string]any{"data": data}, nil
}
