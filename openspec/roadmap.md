# Roadmap: the household moves to teha

The household moves its daily lists to teha. This page holds the order of the
changes that make that safe. The state of each change is in its own folder
under `changes/`, and a finished change is in `changes/archive/`.

## What the household uses

This list is the whole scope. It comes from how the household uses its
present tool, and from nothing else.

| Use | What teha has today | Change |
|---|---|---|
| Two shared lists, added to and ticked by both people, also in the same shop | Sharing, shopping mode, Android and web | `import-scope`, then the move |
| Chores that repeat, and that people postpone more often than they do them | Recurring due dates | `chore-rounds` |
| Sub-tasks, mostly as check lists under one home task | The schema, and part of the clients | `subtask-parity` |
| Comments with images | Comments, with no file | `comment-images` |
| Two phones on one list in a shop | A sync every fifteen minutes on Android | `instant-android-push` |
| An agent and a command line that drive the account | Ten MCP tools and five commands | `full-mcp-cli` |
| Screens that a new person understands at once | Conventions in the code, never written down or checked | `screen-conventions` |

Not in use, and so not in scope: timed and location reminders, durations,
labels, saved filters, priorities, karma and goals, email forwarding, project
templates, voice capture and the calendar sync. What teha already has of these
stays as it is.

## Order

1. **`import-scope`**. The importer takes the named lists only, and sends
   them to the server that runs. The household data itself never enters this
   repository.
2. **A trial import.** Not a change: a copy of the household data goes into a
   scratch database, outside this repository. Each gap it finds becomes a task
   of a change here.
3. **`subtask-parity`**. The home lists do not work without it, so it comes
   before the household moves.
4. **`screen-conventions`**. The partner moves with no training, so each
   screen must work the same way before the move.
5. **The move.** Not a change: the owner and the partner use teha for the four
   live lists, and the old tool stays installed and read-only for two weeks.
6. **`chore-rounds`**. The one place where teha takes a model of its own for
   a known job. The phone fires the round as a local notification, so it
   does not wait for the next change.
7. **`instant-android-push`**.
8. **`comment-images`**.
9. **`full-mcp-cli`**. It comes last so that it covers the features above.

## Ideas with no change yet

- **A task that starts an agent session.** A personal task carries a machine
  and a folder. A command on the laptop opens a terminal workspace tab with an
  agent on the task, and the session reports back as a comment. teha stores
  and shows the work and never runs it: see `docs/PLAN.md` section 13. The
  server does not learn how to start anything. Work for an employer stays in
  the employer's tracker and never enters teha. Write the proposal after
  `full-mcp-cli`, because it needs the claim and report tools.
- **Review actions as tasks.** A weekly review writes its personal actions
  into teha and not as check boxes in a note. It depends on the idea above.
