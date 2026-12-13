package main

import (
	"context"
	"strings"
	"testing"
)

func TestWritesGraphQL(t *testing.T) {
	for doc, want := range map[string]bool{
		`{ viewer { id } }`: false,
		`query Q($id: String!) { issue(id: $id) { title } }`:                                    false,
		"# mutation\n" + `query { issues(filter: {title: {eq: "mutation"}}) { nodes { id } } }`: false,
		`query { mutation: viewer { id } }`:                                                     false,
		`query Q($s: String = "mutation {") { viewer { id } }`:                                  false,
		`mutation { issueDelete(id: "x") { success } }`:                                         true,
		`query A { viewer { id } } mutation B { issueArchive(id: "x") { success } }`:            true,
		"fragment F on Issue { id }\n" + `mutation{issueUpdate(id:"x",input:{}){success}}`:      true,
		`subscription { issue { id } }`:                                                         true,
	} {
		if got := writesGraphQL(doc); got != want {
			t.Errorf("writesGraphQL(%q) = %v, want %v", doc, got, want)
		}
	}
}

func TestAppGraphQLRefusesAMutationWithoutWrite(t *testing.T) {
	_, err := appGraphQL(context.Background(), nil, appRequest{Query: `mutation { issueDelete(id: "x") { success } }`})
	if err == nil || !strings.Contains(err.Error(), "write") {
		t.Fatalf("a mutation ran without write: %v", err)
	}
}
