import test from "node:test";
import assert from "node:assert/strict";
import { settingsOf, sizesOf, linkFor, DEFAULTS } from "./mods/linear/settings.js";

test("settings come from mod.json, kept to their ranges and choices", () => {
  assert.deepEqual(settingsOf(null), { ...DEFAULTS, sent: {} });
  assert.deepEqual(settingsOf("{not json"), { ...DEFAULTS, sent: {} });
  const s = settingsOf(JSON.stringify({ settings: { font_size: 99, scale: "big", placement: "pane", default_tab: "nope", start_prompt: "", teams: ["ENG"], start_assign: false, worktree_command: 3 } }));
  assert.equal(s.font_size, 24);
  assert.equal(s.scale, 1);
  assert.equal(s.placement, "pane");
  assert.equal(s.default_tab, "last");
  // An empty start_prompt is sent (it means no prompt); what isn't set, or doesn't fit, isn't.
  assert.deepEqual(s.sent, { start_prompt: "", start_assign: false, teams: ["ENG"] });
});

test("boxes grow with the larger of font_size and scale", () => {
  assert.deepEqual(sizesOf({ font_size: 13, scale: 1 }), { text: 1, icon: 1, box: 1 });
  assert.deepEqual(sizesOf({ font_size: 19.5, scale: 1.2 }), { text: 1.5, icon: 1.2, box: 1.5 });
});

test("open_with: app opens linear.app links in the desktop app", () => {
  assert.equal(linkFor("https://linear.app/acme/issue/ENG-7", "app"), "linear://acme/issue/ENG-7");
  assert.equal(linkFor("https://linear.app/acme/issue/ENG-7", "browser"), "https://linear.app/acme/issue/ENG-7");
  assert.equal(linkFor("https://github.com/a/b/pull/1", "app"), "https://github.com/a/b/pull/1");
});
