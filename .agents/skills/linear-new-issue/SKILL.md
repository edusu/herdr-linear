---
name: linear-new-issue
description: Create a new issue in Linear, linked to its project, together with its note in Notion made from the Issue template and filled with whatever context is already known. Use whenever the user wants to file, open, create or log an issue, ticket, task or sub-issue in Linear ("crea una issue", "abre un ticket para esto", "file this as an issue"), and when work on one issue turns up a bug or a piece of work that deserves an issue of its own. Not for starting work on an existing issue (linear-ticket) or for other Linear changes (linear).
compatibility: macOS or Linux with jq, a signed-in herdr-linear binary, the ntn CLI logged in to Notion, and the linear and notion-linear skills next to this one.
---

# New Linear issue with its note

An issue here is two things: the issue in Linear, which the team sees, and its note in Notion, which holds what agents and the user know about it. Creating both at once means the next session, usually `/linear-ticket KEY`, starts with the context instead of an empty page.

## 1. Settle what to file

You need a **team**, a **title** and normally a **project**. Take them from what the user said and from the conversation; ask only for what is still missing, and offer the real options instead of an open question:

```bash
L=.claude/skills/linear/linear.sh
$L '{ teams(first: 50) { nodes { key name } } }'
$L '{ projects(first: 50, filter: {state: {nin: ["completed", "canceled"]}}) { nodes { name teams { nodes { key } } } } }'
```

A project belongs to one or more teams, and Linear refuses an issue whose project is not in its team. An issue without a project is allowed, but ask before filing one: its note lands under "No project", away from the rest of the work. When the new issue is a piece of an existing one, it is a sub-issue: pass that issue's key as the parent and use its team and project.

Write the title as the outcome wanted, in the language the user's other issues use.

## 2. Split what you know between Linear and the note

Do not write the same text in both places: two copies drift apart. Put each thing where its reader looks for it.

| Goes in | What |
|---|---|
| Linear description | What has to be true when the issue is done, in a few lines someone on the team can read without the note. Leave it empty when the title says it all. |
| Note: Links | A Jira URL if the user gave one; repos only when they differ from the project's. |
| Note: Context | Why the issue exists, how it was found, constraints, who to ask. |
| Note: Tasks | The steps, when they are already known. |
| Note: Bugs | Defects already observed that this issue has to fix. |
| Note: Log | A dated finding that does not fit above, such as the evidence that led to the issue. |

Leave a section empty when you have nothing for it. An empty section is honest; a guessed one sends the next agent the wrong way. Keep out of both places anything secret: tokens, passwords, keys, customer data.

## 3. Create it

Creating an issue is visible to the whole workspace, so make sure the user asked for this issue. If they gave the title and where it goes and said to create it, go ahead. If you are proposing it yourself, for example for a bug found while working on something else, show the draft (team, project, title, description, what goes in the note) and wait for their yes.

```bash
.claude/skills/linear-new-issue/new.sh --team ACR --project "Cyber PSA" --title "Export invoices as CSV" <<'EOF'
Invoices can be exported as a CSV file that Excel on Windows opens with the right encoding.
EOF
```

`--parent ACR-12` makes it a sub-issue. With no description, end the command with `< /dev/null`. It prints `{"key", "url", "note"}`: the new issue's key, its Linear URL and its note's URL. The note is made from the Issue template with the Linear URL already in Links, and the project's note is made too when it was missing.

If `note` is `null` the issue exists but Notion failed. Do not run the script again, which would file a second issue: say what happened and, once Notion works, run `.claude/skills/notion-linear/note.sh create KEY`.

The script sets nothing else. For an assignee, labels, a priority, a status or a due date, change the issue afterwards with the linear skill.

## 4. Fill the note

Write what step 2 assigned to the note, following "How to write to a section" in the notion-linear skill: `note.sh find KEY` for the page id, then one insert per section after its heading. Context and Links are normally the user's to write; here you are writing them on the user's behalf, from what they told you, so keep to their words and facts and add nothing of your own.

## 5. Report

One or two lines: the key with its Linear URL, the note's URL, and what you put in each. Do not start working on the issue; that begins with `/linear-ticket KEY` when the user wants it.
