# Sub-task parity: a check list under a task, in every client

## Why

The home lists of the household are mostly sub-tasks: one task for a trip or a
project, and a long check list under it. The store, the sync, the
importer and the MCP server hold a parent. The clients do not show one in the
same way, and the web app has almost no code for it. An import of the real
lists gives a flat pile today.

## What changes

**Before.** A sub-task is a row like any other, and the person cannot see what
it belongs to. A new sub-task can only come from the agent or from the import.

**After.**

- A list draws a sub-task under its parent, indented, to four levels. The
  parent shows a count, "3/25", and folds its children with one tap or with
  the arrow keys. The folded state stays on the device.
- The detail sheet of a task has a **Sub-tasks** list with an add field at the
  end. `Enter` adds the next one, so a check list is typed in one go.
- A person makes a task a sub-task by a drag onto a parent on the web, by
  **Move under…** in the row menu on the phone, and by `Tab` and `Shift+Tab`
  on a selected row.
- A completed parent completes its open children, with one Undo. A completed
  child stays visible and struck through under an open parent until the parent
  is completed, as a check list does.
- Shopping mode shows a sub-task as an item of its own, in the aisle of its
  parent.
- A view that is not a project (Today, a filter) shows a sub-task with the
  title of its parent in small type, and not indented.

## Clients

Web and Android. The command line gets `teha add --parent` and an indented
`teha ls`. The MCP server already reads and writes a parent.

## Out of scope

- A sub-task in another project than its parent.
- A repeating parent that resets its children.
- A group in `with subtasks:` (the open line of the filter backlog).

## Specs

- New: `sub-tasks`.
- New: `shopping-mode`, as it works today, plus the sub-task rule.
