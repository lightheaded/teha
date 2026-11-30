# Rules for agents in this repository

## This repository is public

Nothing private goes into a file, a commit message, an issue or a pull request:
no real task, no real list content, no person's name, no hostname and no detail
of a deployment. Write "the owner" and "the partner". A deployment is "managed
outside this repository". No export of a real account enters this tree, and the
test fixtures stay invented.

## Specs come before code

`openspec/specs/` says what teha does now, one folder for each capability.
When a spec and a document disagree, the spec wins. `openspec/config.yaml`
holds the rules for every artifact.

- `docs/PLAN.md`, `docs/POC.md`, `docs/DECISIONS.md` and `docs/research/` are
  the history from before the specs. They are frozen.
- `docs/USAGE.md`, `docs/DEPLOY.md`, `docs/CLIENTS.md` and
  `docs/DEV-SECRETS.md` are guides. A change keeps them true.


- A change to behavior starts as a proposal: `/opsx:propose`. Agree on the
  proposal and its spec delta with the owner before the code.
- **Each feature that a change touches gets a spec.** If the feature has no
  spec yet, the change writes the spec first, as the feature works today, and
  then writes its delta. Do not write a spec for a feature that the change does
  not touch. In time every feature has a spec.
- Build the change with `/opsx:apply` on a branch named for the change.
- Archive it with `/opsx:archive` in the same branch, before the merge. The
  archive folds the delta into the spec.
- A fix that brings the code back to what the spec says needs no proposal.
- `openspec/roadmap.md` holds the order of the changes and the ideas that have
  no change yet. `docs/BACKLOG.md` holds the known gaps from before the specs.
  When a change closes one of its lines, the change removes the line.
- Install the CLI once per machine: `npm i -g @fission-ai/openspec`.

## Screen conventions

Each screen obeys the conventions in the specs `app-frame`, `task-row`,
`quick-add`, `task-detail`, `gestures`, `keyboard` and `vocabulary`. A person
who learned one screen knows where things are on the next one. A change that
needs a new convention writes it into the spec first.

## One grammar, every client

The quick add parser, the filter language, the recurrence rules and the
Markdown renderer each have a corpus in `parser-fixtures/`. A change to a
grammar starts with a case there, and every client must pass it.

## Commits

- Sign every commit.
- Write the subject as a release note: what the person can now do, or what no
  longer goes wrong.
- Run `go test ./...` before a commit. Run `scripts/screenshots.sh --check`
  when a screen changed.
