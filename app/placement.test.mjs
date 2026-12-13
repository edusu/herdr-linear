import test from "node:test";
import assert from "node:assert/strict";
import { placementOf } from "./mods/linear/placement.js";

test("a copy's placement: the popup, a pane beside a terminal, or a tab of its own", () => {
  const panes = [{ pane: "p1", tab: "t1" }, { pane: "p2", tab: "t1" }, { pane: "p3", tab: "t2" }];
  assert.equal(placementOf({ overlay: "o1" }, panes, "t1"), "popup");
  assert.equal(placementOf({ pane: "p2" }, panes, "t1"), "pane");
  assert.equal(placementOf({ pane: "p3" }, panes, "t1"), "tab");
  // Opened as a tab from the palette, with no tab it came from: alone in its tab.
  assert.equal(placementOf({ pane: "p3" }, panes, "t2"), "tab");
  // A pane Herdr doesn't list (yet): beside something.
  assert.equal(placementOf({ pane: "p9" }, panes, "t1"), "pane");
});
