package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// defaultClientID is the public OAuth client (PKCE, no secret) registered for
// this plugin. Override it with `client_id` in config.json to use your own app.
const defaultClientID = "446107c5f38f5735e179c8e06af26ca0"

type config struct {
	ClientID string `json:"client_id"`
	// Base is the ref new worktrees branch from. Empty = the remote's default
	// branch (origin/HEAD), falling back to origin/main.
	Base string `json:"base"`
	// StartPrompt is sent to the new worktree's agent by "start". {identifier},
	// {title} and {url} are substituted. Unset: /linear-ticket where there's a linear-ticket
	// command for Claude Code, a plain prompt elsewhere (startPrompt). Set to
	// "": no prompt is sent.
	StartPrompt *string `json:"start_prompt"`
	// ProjectStartPrompt is what starting a project sends its new worktree's
	// agent. {name} and {url} are substituted. Unset: defaultProjectStartPrompt.
	// Set to "": no prompt is sent.
	ProjectStartPrompt *string `json:"project_start_prompt"`
	// StartState names the status "start" moves an issue to. Empty, or a team
	// without a status of that name: the team's first started one.
	StartState string `json:"start_state"`
	// StartAssign says whether "start" makes an unassigned issue yours.
	StartAssign *bool `json:"start_assign"`
	// Teams limits My issues, Recent and Projects to these team keys. Empty:
	// every team. An issue found by its key or by search shows whatever its team.
	Teams []string `json:"teams"`
	// OpenWith is what opens a Linear link: "browser" (the default) or "app",
	// Linear's desktop app.
	OpenWith string `json:"open_with"`
	// Repos maps a Linear team key to a checkout, for when the picker is opened
	// from a space that is not inside that team's repo.
	Repos map[string]string `json:"repos"`
	// WorktreeCommand, when set, makes a new worktree instead of the plugin's
	// own `git worktree add`: run with sh in the repo, it gets the repo, branch,
	// base and label in HERDR_LINEAR_* variables, and the worktree it leaves on
	// that branch is the one opened, wherever it put it.
	WorktreeCommand string `json:"worktree_command"`
	// AgentWaitSeconds bounds how long "start" waits for an agent to come up in
	// the new worktree before giving up on sending the prompt.
	AgentWaitSeconds int `json:"agent_wait_seconds"`
	// Theme for rendered Markdown: "dark", "light", or empty to ask the terminal.
	Theme string `json:"theme"`
	// TokenStore is where Linux keeps the sign-in: "auto" (the default: the
	// keyring, or a file when there's no Secret Service), "keyring" or "file".
	// macOS always uses the keychain.
	TokenStore string `json:"token_store"`
	// Labels turns the sidebar tokens ($issue, $issue_state, $issue_title)
	// on or off.
	Labels *bool `json:"labels"`
	// LabelRefreshSeconds is how old an issue's status may get before a
	// tick asks Linear again.
	LabelRefreshSeconds int `json:"label_refresh_seconds"`
}

func (c config) labelsOn() bool { return c.Labels == nil || *c.Labels }

func (c config) startAssigns() bool { return c.StartAssign == nil || *c.StartAssign }

// inTeams says whether something of these teams is listed under "teams".
func (c config) inTeams(keys ...string) bool {
	if len(c.Teams) == 0 {
		return true
	}
	for _, k := range keys {
		if slices.ContainsFunc(c.Teams, func(t string) bool { return strings.EqualFold(t, k) }) {
			return true
		}
	}
	return false
}

// linkFor is a linear.app link as open_with wants it opened: the desktop
// app takes the same path under its own scheme.
func (c config) linkFor(u string) string {
	if rest, ok := strings.CutPrefix(u, "https://linear.app/"); ok && c.OpenWith == "app" {
		return "linear://" + rest
	}
	return u
}

// with is c with the app mod's own settings (its mod.json) over config.json's:
// only what the mod can set, and only what it did set.
func (c config) with(s config) config {
	if s.StartPrompt != nil {
		c.StartPrompt = s.StartPrompt
	}
	if s.ProjectStartPrompt != nil {
		c.ProjectStartPrompt = s.ProjectStartPrompt
	}
	if s.StartState != "" {
		c.StartState = s.StartState
	}
	if s.StartAssign != nil {
		c.StartAssign = s.StartAssign
	}
	if len(s.Teams) > 0 {
		c.Teams = s.Teams
	}
	if s.WorktreeCommand != "" {
		c.WorktreeCommand = s.WorktreeCommand
	}
	return c
}

// tokenStore is config's TokenStore, set once it's read, for the token
// storage, which is reached from everywhere without the config.
var tokenStore = "auto"

func pluginID() string {
	if id := os.Getenv("HERDR_PLUGIN_ID"); id != "" {
		return id
	}
	return "herdr-linear"
}

func xdgDir(env, fallback string) string {
	if v := os.Getenv(env); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, fallback)
}

func configDir() string {
	if d := os.Getenv("HERDR_PLUGIN_CONFIG_DIR"); d != "" {
		return d
	}
	return filepath.Join(xdgDir("XDG_CONFIG_HOME", ".config"), "herdr", "plugins", "config", pluginID())
}

func stateDir() string {
	if d := os.Getenv("HERDR_PLUGIN_STATE_DIR"); d != "" {
		return d
	}
	return filepath.Join(xdgDir("XDG_STATE_HOME", ".local/state"), "herdr", "plugins", pluginID())
}

// loadConfig reads config.json. On error it still returns the defaults, so
// commands that don't depend on your settings (sign out, status) keep working
// while the file is broken.
func loadConfig() (config, error) {
	cfg, err := readConfig()
	if err != nil {
		cfg = config{}
	}
	return withDefaults(cfg), err
}

func readConfig() (config, error) {
	cfg := config{}
	data, err := os.ReadFile(filepath.Join(configDir(), "config.json"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return cfg, err
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, errors.New("config.json: " + err.Error())
		}
	}
	switch cfg.TokenStore {
	case "", "auto", "keyring", "file":
	default:
		return cfg, fmt.Errorf("config.json: token_store is %q; it's \"auto\", \"keyring\" or \"file\"", cfg.TokenStore)
	}
	switch cfg.OpenWith {
	case "", "browser", "app":
	default:
		return cfg, fmt.Errorf("config.json: open_with is %q; it's \"browser\" or \"app\"", cfg.OpenWith)
	}
	return cfg, nil
}

func withDefaults(cfg config) config {
	if cfg.ClientID == "" {
		cfg.ClientID = defaultClientID
	}
	if cfg.TokenStore == "" {
		cfg.TokenStore = "auto"
	}
	if cfg.AgentWaitSeconds <= 0 {
		cfg.AgentWaitSeconds = 90
	}
	if cfg.LabelRefreshSeconds <= 0 {
		cfg.LabelRefreshSeconds = 120
	}
	for k, v := range cfg.Repos {
		cfg.Repos[k] = expandHome(v)
	}
	return cfg
}

func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, strings.TrimPrefix(p, "~"))
	}
	return p
}
