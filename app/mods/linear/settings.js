// The mod's settings: the `settings` block of its mod.json, which Better Config edits and
// mod.schema.json describes. Saving mod.json reloads the mod, so they're read once.

export const DEFAULTS = { font_size: 13, scale: 1, placement: "popup", default_tab: "last", open_with: "browser" };
const RANGES = { font_size: [9, 24], scale: [0.8, 1.6] };
const CHOICES = { placement: ["popup", "pane", "tab"], default_tab: ["last", "mine", "projects", "recent"], open_with: ["browser", "app"] };
// What herdr-linear takes with each request, over the config.json of the machine it runs on.
const SENT = { start_prompt: "string", project_start_prompt: "string", start_state: "string", start_assign: "boolean", worktree_command: "string" };

/**
 * mod.json's settings, kept to what mod.schema.json allows: a hand edit that doesn't fit, or an
 * unreadable file, gives the default. `sent` holds only what the person set.
 */
export function settingsOf(raw) {
  let given = {};
  try { given = JSON.parse(raw ?? "{}").settings ?? {}; } catch { /* the defaults */ }
  const out = { ...DEFAULTS, sent: {} };
  for (const [k, [min, max]] of Object.entries(RANGES)) if (typeof given[k] === "number" && Number.isFinite(given[k])) out[k] = Math.min(max, Math.max(min, given[k]));
  for (const [k, choices] of Object.entries(CHOICES)) if (choices.includes(given[k])) out[k] = given[k];
  for (const [k, type] of Object.entries(SENT)) if (typeof given[k] === type) out.sent[k] = given[k];
  if (Array.isArray(given.teams) && given.teams.length && given.teams.every((t) => typeof t === "string")) out.sent.teams = given.teams;
  return out;
}

/** What the sizes are multiplied by: text follows font_size, icons scale, and what holds text the larger of the two, so text always fits. */
export function sizesOf({ font_size, scale }) {
  const text = font_size / DEFAULTS.font_size;
  return { text, icon: scale, box: Math.max(scale, text) };
}

const WEB = "https://linear.app/";
/** A Linear link as open_with wants it: the desktop app takes the same path under linear://. */
export const linkFor = (url, openWith) => (openWith === "app" && url.startsWith(WEB) ? `linear://${url.slice(WEB.length)}` : url);
