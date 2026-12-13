package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The app mod pins the version it downloads; this build says it's that one.
func TestAppVersionIsThePlugins(t *testing.T) {
	toml, err := os.ReadFile("herdr-plugin.toml")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^version = "([^"]+)"`).FindSubmatch(toml)
	if m == nil || string(m[1]) != appVersion {
		t.Fatalf("appVersion %q, herdr-plugin.toml %q", appVersion, m)
	}
	js, err := os.ReadFile("app/mods/linear/main.js")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(js), `const LINEAR_VERSION = "`+appVersion+`"`) {
		t.Fatalf("app/mods/linear/main.js doesn't pin %s", appVersion)
	}
}

func appRun(t *testing.T, req string) map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := runApp(context.Background(), config{}, []string{req}, &out); err != nil {
		t.Fatal(err)
	}
	var res map[string]any
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	return res
}

// The demo's lists come grouped by status, and what's done to an issue stays
// done from one request to the next: a status change, a new issue.
func TestAppDemoKeepsWhatWasDone(t *testing.T) {
	t.Setenv("HERDR_PLUGIN_STATE_DIR", t.TempDir())
	mine := appRun(t, `{"op":"list","tab":"mine","demo":true}`)["issues"].([]any)
	first := mine[0].(map[string]any)
	if first["identifier"] != "HAL-212" || first["group"] != "In Review" || first["branch"] == "" {
		t.Fatalf("first is %v", first)
	}
	id := first["id"].(string)
	appRun(t, `{"op":"set-state","demo":true,"issue":"`+id+`","state":"s-progress"}`)
	d := appRun(t, `{"op":"detail","demo":true,"issue":"`+id+`"}`)
	if d["issue"].(map[string]any)["state"].(map[string]any)["name"] != "In Progress" || len(d["states"].([]any)) != 7 {
		t.Fatalf("after set-state: %v", d["issue"])
	}
	base := d["description"].(string)
	req := func(desc, base string) string {
		b, _ := json.Marshal(map[string]any{"op": "update", "demo": true, "issue": id, "edit": map[string]any{"title": " Renamed ", "description": desc, "base": base}})
		return string(b)
	}
	if up := appRun(t, req("New *text*\nover two lines", base)); up["error"] != nil || up["issue"].(map[string]any)["title"] != "Renamed" {
		t.Fatalf("update: %v", up)
	}
	if got := appRun(t, `{"op":"detail","demo":true,"issue":"`+id+`"}`)["description"]; got != "New *text*\nover two lines" {
		t.Fatalf("after update: %q", got)
	}
	if res := appRun(t, req("Would overwrite", base)); res["error"] == nil {
		t.Fatal("an update over a description that changed since should be refused")
	}
	if res := appRun(t, `{"op":"update","demo":true,"issue":"`+id+`","edit":{"title":"  "}}`); res["error"] == nil {
		t.Fatal("an empty title should be refused")
	}
	// The other fields, set and then taken away ("" is none).
	set := appRun(t, `{"op":"update","demo":true,"issue":"`+id+`","edit":{"priority":1,"assignee":"u-ada","project":"b27c","dueDate":"2026-12-31"}}`)
	if is := set["issue"].(map[string]any); set["error"] != nil || is["priority"] != 1.0 || is["assigneeId"] != "u-ada" || is["project"].(map[string]any)["name"] != "Search 2.0" {
		t.Fatalf("update fields: %v", set)
	}
	if d := appRun(t, `{"op":"detail","demo":true,"issue":"`+id+`"}`); d["dueDate"] != "2026-12-31" || d["priorityLabel"] != "Urgent" {
		t.Fatalf("after update fields: %v %v", d["dueDate"], d["priorityLabel"])
	}
	cleared := appRun(t, `{"op":"update","demo":true,"issue":"`+id+`","edit":{"assignee":"","project":"","dueDate":""}}`)["issue"].(map[string]any)
	if cleared["assignee"] != nil || cleared["project"] != nil || appRun(t, `{"op":"detail","demo":true,"issue":"`+id+`"}`)["dueDate"] != "" {
		t.Fatalf("after clearing: %v", cleared)
	}
	for _, bad := range []string{`{"dueDate":"31/12/2026"}`, `{"priority":7}`, `{"assignee":"u-nobody"}`, `{}`} {
		if res := appRun(t, `{"op":"update","demo":true,"issue":"`+id+`","edit":`+bad+`}`); res["error"] == nil {
			t.Fatalf("%s should be refused", bad)
		}
	}
	if ms := appRun(t, `{"op":"members","demo":true,"team":"t-hal"}`)["members"].([]any); len(ms) != 4 || ms[0].(map[string]any)["isMe"] != true {
		t.Fatalf("members: %v", ms)
	}
	// Comments: oldest first, a reply under what it answers; a new one stays.
	cs := appRun(t, `{"op":"detail","demo":true,"issue":"i-231"}`)["comments"].([]any)
	if len(cs) != 3 || cs[1].(map[string]any)["reply"] != true || cs[2].(map[string]any)["author"] != "Tomás Eriksen" {
		t.Fatalf("comments: %v", cs)
	}
	if res := appRun(t, `{"op":"comment","demo":true,"issue":"i-231","body":" Done in **v2** "}`); res["error"] != nil {
		t.Fatalf("comment: %v", res)
	}
	cs = appRun(t, `{"op":"detail","demo":true,"issue":"i-231"}`)["comments"].([]any)
	if last := cs[len(cs)-1].(map[string]any); len(cs) != 4 || last["body"] != "Done in **v2**" || last["author"] != "Sam Rivera" || last["reply"] != false {
		t.Fatalf("after comment: %v", cs)
	}
	if res := appRun(t, `{"op":"comment","demo":true,"issue":"i-231","body":"  "}`); res["error"] == nil {
		t.Fatal("an empty comment should be refused")
	}
	// A reply goes under the comment it answers, wherever in the thread it was asked from.
	if res := appRun(t, `{"op":"comment","demo":true,"issue":"i-231","body":"Agreed","parent":"c-1"}`); res["error"] != nil {
		t.Fatalf("reply: %v", res)
	}
	cs = appRun(t, `{"op":"detail","demo":true,"issue":"i-231"}`)["comments"].([]any)
	if r := cs[2].(map[string]any); r["body"] != "Agreed" || r["reply"] != true || r["thread"] != "c-1" || cs[0].(map[string]any)["thread"] != "c-1" {
		t.Fatalf("after reply: %v", cs)
	}
	// Labels: the team's, all of an issue's replaced at once.
	if ls := appRun(t, `{"op":"labels","demo":true,"team":"t-hal"}`)["labels"].([]any); len(ls) != 4 || ls[0].(map[string]any)["id"] != "l-bug" {
		t.Fatalf("labels: %v", ls)
	}
	if res := appRun(t, `{"op":"update","demo":true,"issue":"i-231","edit":{"labels":["l-sync"]}}`); res["error"] != nil {
		t.Fatalf("set labels: %v", res)
	}
	if ls := appRun(t, `{"op":"detail","demo":true,"issue":"i-231"}`)["labels"].([]any); len(ls) != 1 || ls[0].(map[string]any)["name"] != "sync" {
		t.Fatalf("after labels: %v", ls)
	}
	if res := appRun(t, `{"op":"update","demo":true,"issue":"i-231","edit":{"labels":["l-nope"]}}`); res["error"] == nil {
		t.Fatal("an unknown label should be refused")
	}
	// A sub-issue, with everything the form takes: its parent lists it, and it names its parent.
	sub := appRun(t, `{"op":"create","demo":true,"new":{"team":"t-hal","title":"Fold tags too","assignee":"u-ada","assignToMe":true,"labels":["l-search"],"dueDate":"2026-12-24","parent":"i-231"}}`)
	subID := sub["issue"].(map[string]any)["id"].(string)
	if sub["error"] != nil || sub["issue"].(map[string]any)["assigneeId"] != "u-ada" {
		t.Fatalf("sub-issue: %v", sub)
	}
	sd := appRun(t, `{"op":"detail","demo":true,"issue":"`+subID+`"}`)
	if sd["parent"].(map[string]any)["identifier"] != "HAL-231" || sd["dueDate"] != "2026-12-24" || len(sd["labels"].([]any)) != 1 {
		t.Fatalf("sub-issue's detail: %v", sd)
	}
	if kids := appRun(t, `{"op":"detail","demo":true,"issue":"i-231"}`)["children"].([]any); len(kids) != 1 || kids[0].(map[string]any)["id"] != subID {
		t.Fatalf("children: %v", kids)
	}
	if res := appRun(t, `{"op":"create","demo":true,"new":{"team":"t-hal","title":"x","dueDate":"soon"}}`); res["error"] == nil {
		t.Fatal("a due date that isn't one should be refused")
	}
	// Archived: out of the lists.
	if res := appRun(t, `{"op":"archive","demo":true,"issue":"`+subID+`"}`); res["note"] != "Archived "+sub["issue"].(map[string]any)["identifier"].(string) {
		t.Fatalf("archive: %v", res)
	}
	if res := appRun(t, `{"op":"detail","demo":true,"issue":"`+subID+`"}`); res["error"] == nil {
		t.Fatal("an archived issue is gone")
	}
	made := appRun(t, `{"op":"create","demo":true,"new":{"team":"t-hal","title":"Widgets show the last note","assignToMe":true}}`)
	key := made["issue"].(map[string]any)["identifier"].(string)
	recent := appRun(t, `{"op":"list","tab":"recent","demo":true}`)["issues"].([]any)
	if len(recent) == 0 || recent[0].(map[string]any)["identifier"] != key || recent[0].(map[string]any)["group"] != "" {
		t.Fatalf("recent: %v", recent)
	}
	found := appRun(t, `{"op":"find","demo":true,"key":"`+strings.ToLower(key)+`"}`)["issues"].([]any)
	if len(found) != 1 {
		t.Fatalf("find %s: %v", key, found)
	}
	if hits := appRun(t, `{"op":"search","demo":true,"query":"accents"}`)["issues"].([]any); len(hits) != 1 {
		t.Fatalf("search: %v", hits)
	}
	if res := appRun(t, `{"op":"create","demo":true,"new":{"team":"t-hal","title":"  "}}`); res["error"] == nil {
		t.Fatal("an issue without a title should be refused")
	}
}

// Start checks the issue before anything changes: never a coworker's.
func TestAppStartRefusesACoworkersIssue(t *testing.T) {
	t.Setenv("HERDR_PLUGIN_STATE_DIR", t.TempDir())
	src := newDemoSource()
	var theirs issue
	for _, is := range src.issues {
		if is.Assignee != nil && !is.Assignee.IsMe && isOpenState(is.State.Type) {
			theirs = is
			break
		}
	}
	if theirs.ID == "" {
		t.Skip("the demo has no coworker's open issue")
	}
	res := appRun(t, `{"op":"check-start","demo":true,"issue":"`+theirs.ID+`"}`)
	if !strings.Contains(res["error"].(string), "assigned to") {
		t.Fatalf("check-start: %v", res)
	}
	res = appRun(t, `{"op":"start","demo":true,"issue":"`+theirs.ID+`"}`)
	if res["error"] == nil {
		t.Fatal("start went ahead on a coworker's issue")
	}
}

// A job's answer is there once, when it's done; a job id is only ever one.
func TestAppJobAnswersOnce(t *testing.T) {
	t.Setenv("HERDR_PLUGIN_STATE_DIR", t.TempDir())
	id := "0123456789abcdef"
	_ = os.MkdirAll(filepath.Dir(jobPath(id)), 0o700)
	_ = os.WriteFile(jobPath(id), []byte(`{"done":false}`), 0o600)
	if res := appRun(t, `{"op":"job","job":"`+id+`"}`); res["done"] != false {
		t.Fatal(res)
	}
	_ = finishJob(id, map[string]any{"path": "/x"})
	if res := appRun(t, `{"op":"job","job":"`+id+`"}`); res["done"] != true {
		t.Fatal(res)
	}
	if res := appRun(t, `{"op":"job","job":"`+id+`"}`); res["error"] == nil {
		t.Fatal("a job's answer is given once")
	}
	if res := appRun(t, `{"op":"job","job":"../x"}`); res["error"] == nil {
		t.Fatal("a job id is only ever a job id")
	}
}

func shell(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// check-worktrees names only the paths that surely aren't worktrees: a
// removed one and a plain folder, never one that's there.
func TestAppCheckWorktrees(t *testing.T) {
	root := exactRepoFixture(t)
	repo := initExactRepo(t, root, "notes")
	kept, removed, plain := filepath.Join(root, "kept"), filepath.Join(root, "removed"), filepath.Join(root, "plain")
	shell(t, repo, "git", "worktree", "add", "-q", "-b", "kept", kept)
	shell(t, repo, "git", "worktree", "add", "-q", "-b", "removed", removed)
	shell(t, repo, "git", "worktree", "remove", removed)
	if err := os.Mkdir(plain, 0o755); err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(map[string]any{"op": "check-worktrees", "paths": []string{kept, removed, plain}})
	var out bytes.Buffer
	if err := runApp(context.Background(), config{}, []string{string(data)}, &out); err != nil {
		t.Fatal(err)
	}
	var got struct{ Gone []string }
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if want := []string{removed, plain}; strings.Join(got.Gone, "|") != strings.Join(want, "|") {
		t.Fatalf("gone %q, want %q", got.Gone, want)
	}
}

// The app's worktrees go where its own worktree mod puts them, on the
// issue's branch from the base; a second ask finds the first; outside a
// repo, it says how to give it one.
func TestAppWorktree(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(k, "Test")
	}
	for _, k := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "test@example.com")
	}
	root, _ := filepath.EvalSymlinks(t.TempDir())
	home := filepath.Join(root, "home")
	t.Setenv("HOME", home)
	repo := filepath.Join(root, "notes")
	shell(t, root, "git", "init", "-q", "-b", "main", repo)
	shell(t, repo, "git", "commit", "-q", "--allow-empty", "-m", "init")
	ctx := context.Background()
	cfg := config{Base: "main", StartPrompt: new("Work on {identifier}: {url}")}
	tr := appTree{Branch: "sam/hal-212-merge", TeamKey: "HAL", Identifier: "HAL-212", URL: "https://linear.app/halcyon/issue/HAL-212"}

	res, err := appWorktree(ctx, cfg, tr, []string{filepath.Join(repo)}, "")
	if err != nil {
		t.Fatal(err)
	}
	got := res.(map[string]any)
	path := got["path"].(string)
	if want := filepath.Join(home, ".herdr", "worktrees", "notes", "sam-hal-212-merge"); path != want || got["created"] != true {
		t.Fatalf("made %v, want %s", got, want)
	}
	if b := shell(t, path, "git", "branch", "--show-current"); b != tr.Branch {
		t.Fatalf("on %q", b)
	}
	if got["prompt"] != "Work on HAL-212: https://linear.app/halcyon/issue/HAL-212" {
		t.Fatalf("prompt %q", got["prompt"])
	}
	again, err := appWorktree(ctx, cfg, tr, []string{repo}, "")
	if err != nil || again.(map[string]any)["created"] != false || again.(map[string]any)["path"] != path {
		t.Fatalf("again: %v %v", again, err)
	}
	// The team's mapped repo wins over where you are.
	cfg.Repos = map[string]string{"halcyon/HAL": repo}
	tr2 := tr
	tr2.Branch, tr2.WorkspaceKey = "sam/hal-213-other", "halcyon"
	if _, err := appWorktree(ctx, cfg, tr2, []string{root}, ""); err != nil {
		t.Fatalf("mapped repo: %v", err)
	}
	// Nowhere to make it.
	cfg.Repos = nil
	_, err = appWorktree(ctx, cfg, appTree{Branch: "x", TeamKey: "OPS"}, []string{root}, "")
	if e := appError(err); e["noRepo"] != true {
		t.Fatalf("no repo: %v", e)
	}
	// Its folder deleted outside git: made again, not answered with the missing path.
	if err := os.RemoveAll(path); err != nil {
		t.Fatal(err)
	}
	if again, err := appWorktree(ctx, cfg, tr, []string{repo}, ""); err != nil || again.(map[string]any)["created"] != true {
		t.Fatalf("after its folder went: %v %v", again, err)
	}
	if err := removeAppWorktree(ctx, path); err != nil {
		t.Fatal(err)
	}
	if err := removeAppWorktree(ctx, repo); err == nil {
		t.Fatal("removed the repo's own checkout")
	}
}
