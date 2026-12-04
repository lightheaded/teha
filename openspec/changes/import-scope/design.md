# Design: import scope

## One mapper, two targets

The mapper reads two things from its target and writes one: the rows that
already exist (projects and labels by name, sections by project and name,
tasks by `source_ref`), and then the commands. Both are behind one small
interface:

```go
type Target interface {
    Existing() (*Existing, error)   // the rows of the account
    Apply([]store.Command) (version int64, results []store.Result, err error)
    Version() (int64, error)
}
```

- `todoist.DB` wraps `*store.Store`, as the code did before.
- `serverTarget` in `cmd/teha` wraps the command line client. `Existing`
  runs one full pull (`POST /v1/sync` with `since` 0) and builds the same
  maps. `Apply` sends batches of at most 200 commands, the limit of the sync
  endpoint, and reads the result of each command.
- `Existing` carries the inbox of the account. A server gives each account
  its own inbox, so a Todoist inbox maps onto the inbox of the token, not
  onto the fixed id of a file.

The idempotence key of each command stays the Todoist id, so a second run
against either target writes nothing, and a run with one more `--project`
writes only the new rows.

## The scope

The scope filters the sync payload before the mapper runs: projects by name,
then their child projects, sections, tasks and comments by project id. So the
mapper keeps its tests, and the scope has its own.

A child project of a project in scope is in scope too. A guess that this is
what a person means by a list with sub-lists. The summary names each child
that came in this way.

## What another client sees

The rows arrive as normal commands of the account of the token, so each
client of that account pulls them at its next sync, and a client of another
account sees nothing until a list is shared. Measured: no. A few hundred rows
is a normal delta, far under the size where a client needs a reset.

## Cost for an agent

None. No MCP tool changes.
