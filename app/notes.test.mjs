import test from "node:test";
import assert from "node:assert/strict";
import { notePage, titleIs } from "./mods/linear/notes.js";
import { passes, regroup, NO_FILTERS } from "./mods/linear/lists.js";

test("an issue's page is the one whose title starts with its key", () => {
  assert.ok(titleIs("ACR-12 Add export", "acr-12", true));
  assert.ok(titleIs("ACR-12: anything", "ACR-12", true));
  assert.ok(!titleIs("ACR-123 Other", "ACR-12", true));
  assert.ok(!titleIs("Cyber PSA notes", "Cyber PSA"));
});

// A Notion with a root page "root" holding one project page, and what was asked of it.
// With templates, { title: Markdown }, the root holds a _Templates page with those under it.
function fakeNotion(templates) {
  const pages = { root: [["p1", "Cyber PSA"]], p1: [["i1", "ACR-1 Old"]] };
  if (templates) {
    pages.root.push(["t", "_Templates"]);
    pages.t = Object.keys(templates).map((title) => [title, title]);
  }
  const calls = [];
  let n = 0;
  const ntn = async (args) => {
    calls.push(args);
    const list = /^v1\/blocks\/(.+)\/children$/.exec(args[1]);
    if (list) return { results: (pages[list[1]] ?? []).map(([id, title]) => ({ id, type: "child_page", child_page: { title } })), next_cursor: null };
    if (args[1] === "v1/pages") {
      const body = JSON.parse(args[3]);
      const id = `new${++n}`;
      (pages[body.parent.page_id] ??= []).push([id, body.properties.title.title[0].text.content]);
      return { id };
    }
    const markdown = /^v1\/pages\/(.+)\/markdown$/.exec(args[1]);
    if (markdown && args.length === 2) return { markdown: templates?.[markdown[1]] ?? "" };
    return {};
  };
  return { ntn, pages, calls };
}

test("a page that exists is found, and nothing is made", async () => {
  const { ntn, calls } = fakeNotion();
  assert.equal(await notePage(ntn, "root", { project: { name: "cyber psa", url: "u" }, issue: { key: "ACR-1", title: "Renamed since", url: "u" } }), "i1");
  assert.ok(calls.every((c) => c[1].endsWith("/children")));
});

test("a missing page is made under its project, the project's too", async () => {
  const { ntn, pages, calls } = fakeNotion();
  assert.equal(await notePage(ntn, "root", { project: null, issue: { key: "EDU-7", title: "Loose end", url: "https://linear.app/x/issue/EDU-7" } }), "new2");
  assert.deepEqual(pages.root[1], ["new1", "No project"]);
  assert.deepEqual(pages.new1, [["new2", "EDU-7 Loose end"]]);
  assert.equal(JSON.parse(calls.at(-1)[5]).insert_content.content, "https://linear.app/x/issue/EDU-7");
  assert.equal(await notePage(ntn, "root", { project: { name: "Cyber PSA", url: "u" }, issue: null }), "p1");
});

const inserted = (calls) => calls.filter((c) => c.includes("PATCH")).map((c) => JSON.parse(c[5]).insert_content.content);

test("a page that's made starts from its template, with its Linear link in it", async () => {
  const { ntn, calls } = fakeNotion({ Issue: "## Links\n- Linear: \\{\\{linear_url\\}\\}\n## Log", Project: "Project: {{linear_url}}" });
  await notePage(ntn, "root", { project: { name: "Billing", url: "https://linear.app/x/project/billing-$&" }, issue: { key: "BIL-3", title: "Refunds", url: "https://linear.app/x/issue/BIL-3?a=1&b=$1" } });
  await notePage(ntn, "root", { project: null, issue: { key: "EDU-7", title: "Loose end", url: "https://linear.app/x/issue/EDU-7" } });
  assert.deepEqual(inserted(calls), [
    "Project: https://linear.app/x/project/billing-$&",
    "## Links\n- Linear: https://linear.app/x/issue/BIL-3?a=1&b=$1\n## Log",
    "Issues that belong to no Linear project.",
    "## Links\n- Linear: https://linear.app/x/issue/EDU-7\n## Log",
  ]);
});

test("without its template, or with an empty one, a page that's made starts with its Linear link", async () => {
  const { ntn, calls } = fakeNotion({ Issue: "" });
  await notePage(ntn, "root", { project: { name: "Billing", url: "https://linear.app/x/project/billing" }, issue: { key: "BIL-3", title: "Refunds", url: "https://linear.app/x/issue/BIL-3" } });
  assert.deepEqual(inserted(calls), ["https://linear.app/x/project/billing", "https://linear.app/x/issue/BIL-3"]);
});

test("filters and groups over a list", () => {
  const st = (name, type, position) => ({ name, type, position });
  const is = [
    { id: "a", priority: 0, state: st("Backlog", "backlog", 1), project: { id: "p", name: "Zeta" } },
    { id: "b", priority: 1, state: st("In Progress", "started", 3), project: null },
    { id: "c", priority: 3, state: st("Todo", "unstarted", 2), project: { id: "q", name: "alpha" } },
  ];
  assert.equal(is.filter((x) => passes(x, NO_FILTERS)).length, 3);
  assert.deepEqual(is.filter((x) => passes(x, { state: "Todo", priority: "", project: "" })).map((x) => x.id), ["c"]);
  assert.deepEqual(is.filter((x) => passes(x, { state: "", priority: 0, project: "" })).map((x) => x.id), ["a"]);
  assert.deepEqual(is.filter((x) => passes(x, { state: "", priority: "", project: "none" })).map((x) => x.id), ["b"]);
  const names = ["No priority", "Urgent", "High", "Medium", "Low"];
  assert.deepEqual(regroup(is, "status", names).map((r) => r.issue.id), ["b", "c", "a"]);
  assert.deepEqual(regroup(is, "priority", names).map((r) => [r.issue.id, r.group]), [["b", "Urgent"], ["c", "Medium"], ["a", "No priority"]]);
  assert.deepEqual(regroup(is, "project", names).map((r) => r.group), ["alpha", "Zeta", "No project"]);
  assert.deepEqual(regroup(is, "none", names).map((r) => r.group), ["", "", ""]);
});
