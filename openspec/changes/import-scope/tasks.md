# Tasks: import scope

## 1. Spec of today

- [ ] 1.1 Tests hold each requirement of `todoist-import` that the importer meets today, before any change

## 2. Scope

- [ ] 2.1 `--project` limits the payload to the named projects and their child projects
- [ ] 2.2 A name that matches nothing stops the import before a write, and lists the names
- [ ] 2.3 The summary names the projects in scope and the projects left out

## 3. Server target

- [ ] 3.1 The mapper reads and writes through a target, and the database target keeps every test green
- [ ] 3.2 `--server` reads the account with a pull and sends batches of 200 commands
- [ ] 3.3 A second run against a server writes nothing, in a test with a real server on a test port
- [ ] 3.4 `--server` and `--db` together stop the command before a write

## 4. Close

- [ ] 4.1 `docs/USAGE.md` describes the two flags
- [ ] 4.2 Run `go test ./...`
