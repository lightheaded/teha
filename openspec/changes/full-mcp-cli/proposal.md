# A full MCP server and command line

## Why

The agent is the third member of the household, and the owner now does more
through an agent than through an app. The MCP server has ten tools. An agent
can read, add, change and complete a task, add a project and comment. It
cannot delete a task, move one into a section, make or change a section,
change or archive a project, share a list, set a reminder or read who did
what. The command line has five commands: `add`, `ls`, `done`, `today` and
`projects`. A script cannot do what a person does in the app, so the agent
falls back to the browser, or the owner does it by hand.

## What changes

**Before.** An agent covers the daily path only. Everything else needs a
screen.

**After.** Whatever a person can do in the web app, an agent and a script can
do, with one named exception.

- **MCP.** Tools for the rest of the task life (delete, restore, reopen, move
  between projects, sections and parents, reorder), for sections, for projects
  (change, archive, delete, share and take a share back), for labels, for
  reminders, for comments (change and delete one's own), for chores (done,
  skip, history), for saved views, and for the activity log. Each list tool
  pages and takes a filter. The count of tools stays small: one tool takes a
  batch, and an action is an argument, not a tool. The design gives the cost
  of the tool list in tokens, and it has a limit.
- **Command line.** `teha` gets the same reach, as nouns with verbs:
  `teha task`, `teha project`, `teha section`, `teha label`, `teha comment`,
  `teha chore`, `teha reminder`, `teha activity`. Each command takes `--json`
  for a script and prints a table for a person. The five short commands of
  today stay as they are. `teha login` stores the server address and the
  token in the keychain of the system, so no token is in a shell history.
- **A token for an agent.** The owner makes a named token for an agent in
  Settings, sees when it was last used, and revokes it. The activity log names
  the token that wrote, so the household can tell what the agent did.
- **The exception.** An agent token cannot invite a person, remove an account,
  or make and revoke a token. Those stay with a person in the browser.

## Clients

MCP, the command line, and the Settings panel of the web app for the tokens.

## Out of scope

- Starting an agent from a task. See the roadmap.
- A webhook.
- Compatibility with the API or the command line of another task manager.

## Specs

- New: `mcp-server`, the ten tools as they work today, plus the new ones.
- New: `command-line`, the five commands as they work today, plus the new ones.
- New: `device-tokens`.
