// Where the mod is shown: the ⌘L popup, a pane beside a terminal, or a tab of its own.

export const PLACEMENTS = [
  { key: "popup", label: "Popup", about: "Float over the window" },
  { key: "pane", label: "Pane", about: "Keep it beside the terminal" },
  { key: "tab", label: "Tab", about: "Give it a tab of its own" },
];

/**
 * This copy's placement, from its own ids ({overlay, pane}), Herdr's panes and the tab it was opened from.
 * A pane outside that tab, or alone in its tab, is a tab.
 */
export function placementOf(own, panes, origin) {
  if (own?.overlay) return "popup";
  const mine = panes.find((x) => x.pane === own?.pane);
  if (!mine) return "pane";
  return mine.tab !== origin || panes.filter((x) => x.tab === mine.tab).length === 1 ? "tab" : "pane";
}
