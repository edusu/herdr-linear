// What a list of issues shows: the filters over it, and how it's grouped.

/** No filter: every issue passes. */
export const NO_FILTERS = { state: "", priority: "", project: "" };

/** Whether an issue passes the filters: a status's name, a priority (0 to 4), a project's id or "none". */
export function passes(is, f) {
  return (!f.state || is.state?.name === f.state)
    && (f.priority === "" || is.priority === f.priority)
    && (!f.project || (is.project?.id ?? "none") === f.project);
}

// Work in flight first, then what's next, then the pile: stateRank in linear.go.
const STATE_RANK = { started: 0, unstarted: 1, triage: 2, backlog: 3, completed: 4, canceled: 5 };

/**
 * The issues as rows under headings of `by`: "status", "priority" (urgent first, none last),
 * "project" (by name, none last) or "none" (no headings). Within a heading they keep their order.
 */
export function regroup(issues, by, priorities) {
  const of = {
    status: (x) => ({ group: x.state.name, color: x.state.color, rank: [STATE_RANK[x.state.type] ?? 9, x.state.position ?? 0] }),
    priority: (x) => ({ group: priorities[x.priority], color: null, rank: [x.priority || 9, 0] }),
    project: (x) => ({ group: x.project?.name ?? "No project", color: null, rank: [x.project ? 0 : 1, (x.project?.name ?? "").toLowerCase()] }),
    none: () => ({ group: "", color: null, rank: [0, 0] }),
  }[by];
  const rows = issues.map((issue, i) => ({ issue, i, ...of(issue) }));
  const cmp = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
  rows.sort((a, b) => cmp(a.rank[0], b.rank[0]) || cmp(a.rank[1], b.rank[1]) || cmp(a.group, b.group) || a.i - b.i);
  return rows.map(({ issue, group, color }) => ({ issue, group, color }));
}
