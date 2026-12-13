package main

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestStartIssueFollowsStartStateAndStartAssign(t *testing.T) {
	fakeStore(t, &tokens{AccessToken: "a", ExpiresAt: time.Now().Add(time.Hour)})
	var mutation map[string]any
	// No viewer request: with start_assign off, nobody is looked up.
	fakeLinear(t,
		reply(200, map[string]any{"data": map[string]any{"team": map[string]any{"states": map[string]any{"nodes": []any{
			map[string]any{"id": "progress", "name": "In Progress", "type": "started", "position": 2},
			map[string]any{"id": "doing", "name": "Doing", "type": "started", "position": 3},
		}}}}}),
		func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Variables map[string]any `json:"variables"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			mutation = body.Variables
			reply(200, map[string]any{"data": map[string]any{"issueUpdate": map[string]any{"success": true}}})(w, r)
		},
	)
	is := mkIssue("HAL-9", "unstarted", "Todo", 1, 0)
	c := &linearClient{cfg: config{StartState: "doing", StartAssign: new(false)}}
	if err := c.startIssue(context.Background(), is); err != nil {
		t.Fatal(err)
	}
	input := mutation["input"].(map[string]any)
	if input["stateId"] != "doing" || input["assigneeId"] != nil {
		t.Fatalf("mutation variables %v", mutation)
	}
}

func TestAnEmptyStartPromptSendsNone(t *testing.T) {
	r := rig(t)
	loaded := todo("ENG-8")
	src := fakeLinearSource{fresh: loaded}
	src.calls = &r.calls
	got := doWorktree(context.Background(), config{StartPrompt: new("")}, src, "/repo", issueTarget(loaded), &loaded, true)
	if got.err != nil || got.note != "" || strings.Contains(strings.Join(r.calls, " "), "prompt:") {
		t.Fatalf("%+v, calls %v", got, r.calls)
	}
	r.calls = nil
	p := project{Name: "Offline sync", URL: "https://linear.app/acme/project/offline-sync-a1b2c3"}
	if got := doProjectStart(context.Background(), config{ProjectStartPrompt: new("")}, "/repo", p); got.err != nil || strings.Contains(strings.Join(r.calls, " "), "prompt:") {
		t.Fatalf("project: %+v, calls %v", got, r.calls)
	}
}

func TestTheModsSettingsGoOverConfigJSON(t *testing.T) {
	base := config{StartPrompt: new("mine"), StartState: "Doing", Teams: []string{"ENG"}, Base: "main"}
	var sent config
	if err := json.Unmarshal([]byte(`{"start_prompt": "", "teams": ["web"], "start_assign": false}`), &sent); err != nil {
		t.Fatal(err)
	}
	got := base.with(sent)
	if *got.StartPrompt != "" || got.StartState != "Doing" || got.startAssigns() || got.Base != "main" {
		t.Fatalf("%+v", got)
	}
	if !got.inTeams("WEB") || got.inTeams("ENG") || got.inTeams() || !(config{}).inTeams() {
		t.Fatalf("teams %v", got.Teams)
	}
}

func TestOpenWithTheAppUsesItsScheme(t *testing.T) {
	u := "https://linear.app/acme/issue/ENG-7/title"
	if got := (config{OpenWith: "app"}).linkFor(u); got != "linear://acme/issue/ENG-7/title" {
		t.Fatal(got)
	}
	if got := (config{}).linkFor(u); got != u {
		t.Fatal(got)
	}
}
