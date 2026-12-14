// The Notion page that mirrors a Linear project or issue: the notion-linear skill's tree
// (its note.sh), a root page, a page per project under it and a page per issue under its project.

/** The page of the issues that belong to no project. */
export const NO_PROJECT = "No project";

/** Whether a page titled `title` is `text`'s: the same, or for an issue's key, one that starts with it. */
export function titleIs(title, text, key = false) {
  const s = title.toLowerCase(), t = text.toLowerCase();
  return s === t || (key && s.startsWith(t) && !/[0-9a-z]/.test(s[t.length] ?? ""));
}

export const pageUrl = (id) => `https://www.notion.so/${id.replaceAll("-", "")}`;

/**
 * The id of the page for `what`: { project: { name, url } | null, issue: { key, title, url } | null },
 * an issue's under its project's. A page that's missing is made from its template, the page Issue or Project
 * under _Templates in the root, with its Linear link for {{linear_url}}; with no template, the link is all it has.
 * `ntn(args)` runs the Notion CLI and gives its answer, parsed.
 */
export async function notePage(ntn, root, { project, issue }) {
  const child = async (parent, text, key) => {
    for (let cursor; ; ) {
      const page = await ntn(["api", `v1/blocks/${parent}/children`, "page_size==100", ...(cursor ? [`start_cursor==${cursor}`] : [])]);
      const hit = (page.results ?? []).find((b) => b.type === "child_page" && titleIs(b.child_page.title, text, key));
      if (hit) return hit.id;
      if (!(cursor = page.next_cursor)) return null;
    }
  };
  const create = async (parent, title, body) => {
    const made = await ntn(["api", "v1/pages", "-d", JSON.stringify({ parent: { page_id: parent }, properties: { title: { title: [{ text: { content: title } }] } } })]);
    if (!made?.id) throw new Error(`Notion didn't create "${title}"`);
    await ntn(["api", `v1/pages/${made.id}/markdown`, "-X", "PATCH", "-d", JSON.stringify({ type: "insert_content", insert_content: { content: body } })]);
    return made.id;
  };
  const template = async (title, url) => {
    const dir = await child(root, "_Templates", false);
    const id = dir && (await child(dir, title, false));
    const markdown = id ? (await ntn(["api", `v1/pages/${id}/markdown`])).markdown : "";
    // Notion gives the placeholder back escaped, \{\{linear_url\}\}.
    return markdown ? markdown.replace(/\\?\{\\?\{linear_url\\?\}\\?\}/g, () => url) : url;
  };
  const name = project?.name ?? NO_PROJECT;
  const pid = (await child(root, name, false)) ??
    (await create(root, name, !project ? "Issues that belong to no Linear project." : project.url ? await template("Project", project.url) : name));
  if (!issue) return pid;
  return (await child(pid, issue.key, true)) ?? (await create(pid, `${issue.key} ${issue.title}`, await template("Issue", issue.url)));
}
