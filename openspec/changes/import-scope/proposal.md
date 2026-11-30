# Import scope: bring some lists, into a server that runs

## Why

`teha import` reads a Todoist account and writes every active project into a
database file. That fits a first start with an empty file. It does not fit a
household that already uses teha:

- A person often wants a few lists from Todoist, not every old project.
- The live database belongs to a server that runs, with a replica beside it.
  A second writer on that file is not safe, and the server has to stop.

## What changes

**Before.** `teha import --token <t> --db teha.db` writes every active
project into the file. To reach a live server, an operator stops it, copies
a file in, and starts it again.

**After.**

- `--project <name>` limits the import to the projects with that name. The
  flag repeats. A name matches with no regard to case. A name that matches no
  project stops the import before it writes, and the command lists the names
  that Todoist sent.
- A task of a project out of scope is not written. Today such a task goes to
  the inbox when its project is missing; with a scope, it stays out.
- `--server <url>` sends the commands to a server that runs, through
  `POST /v1/sync`, as the account of the token. It reads what that account
  already holds with a pull, so a second run writes nothing. The token comes
  from `TEHA_TOKEN` or the token file of the command line client, as for
  every other client command. `--server` and `--db` exclude each other.
- The summary says which projects were in scope and which were left out.

## Clients

The command line only.

## Out of scope

- An import of completed tasks, archived projects or the activity log.
- An import from a file. The importer reads Todoist live.
- A change to the mapping of a task, a section, a comment or a rule.

## Screen conventions

Not applicable. No screen changes.

## Specs

- New: `todoist-import`, as the importer works today, plus the scope and the
  server target.
