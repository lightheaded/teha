# Spec Delta

## ADDED Requirements

### Requirement: The import writes a Todoist account into teha
`teha import` MUST read the Todoist account of the token and write its active projects, sections, tasks, sub-tasks, labels and task comments into teha. A task MUST keep its title, description, priority, labels, due date, time and zone, deadline, duration, parent, section, completion and its Todoist id. Priority 1 in teha MUST be the most urgent. `--dry-run` MUST print the summary and write nothing.

#### Scenario: A sub-task three levels deep
- **WHEN** the account holds a task with a sub-task that has a sub-task
- **THEN** teha holds the three tasks, and each one points at the right parent

#### Scenario: A task of a missing project, with no scope
- **WHEN** a task names a project that is deleted, archived or missing, and the import has no `--project` flag
- **THEN** the task arrives in the inbox

#### Scenario: An empty title
- **WHEN** a task has no title
- **THEN** it arrives with the title "(no title)" and keeps its description

#### Scenario: A comment
- **WHEN** a task has two comments
- **THEN** the task in teha has two comments, oldest first, each with its original time

### Requirement: A recurrence becomes a rule, or stays as words
The import MUST convert the recurrence words of a task to a rule. Words that start with `every!` MUST set the rule to count from the completion. When the words do not convert, the task MUST arrive without a rule, its description MUST hold the words, and the summary MUST list them.

#### Scenario: Every two weeks
- **WHEN** a task repeats "every 2 weeks"
- **THEN** the task in teha repeats every second week from its due date

#### Scenario: Words that do not convert
- **WHEN** a task repeats with words that teha does not know
- **THEN** the task arrives with its due date and no rule, and its description holds the line "Repeat: " with the words

### Requirement: A second run writes nothing
The import MUST give each row the same identity on each run. A second run over the same account MUST write no row. A run that a cut stopped MUST finish the rows that it left half written.

#### Scenario: Run it twice
- **WHEN** the person runs the same import twice
- **THEN** the second summary says 0 new rows, and no client pulls a change

### Requirement: The import takes a scope
`--project <name>` MUST limit the import to the projects with that name and to their child projects, with no regard to case. The flag MUST repeat. A task, section or comment of a project out of scope MUST NOT be written. A name that matches no project MUST stop the import before a write, and the command MUST list the project names that Todoist sent. The summary MUST name the projects in scope.

#### Scenario: Two lists
- **WHEN** the person runs `teha import --project Groceries --project Garden`
- **THEN** teha holds those two projects with their sections and active tasks, and no other task of the account

#### Scenario: A wrong name
- **WHEN** a `--project` name matches no project
- **THEN** the command lists the project names and writes nothing

#### Scenario: A wider scope later
- **WHEN** the person runs the import again with one more `--project`
- **THEN** only the rows of the new project are written

### Requirement: The import reaches a server that runs
`teha import --server <url>` MUST send its commands to that server as the account of the token, and MUST NOT open a database file. The token MUST come from `TEHA_TOKEN` or from the token file of the command line client. The rows MUST belong to that account. `--db` and `--server` together MUST stop the command before a write.

#### Scenario: A household that already uses teha
- **WHEN** the owner runs `teha import --project Garden --server https://teha.example` while the server runs
- **THEN** the project and its tasks appear in the clients of the owner at their next sync, the server does not restart, and no other row changes

#### Scenario: Both targets
- **WHEN** the person gives `--db` and `--server`
- **THEN** the command stops with a message that names the two flags, and it writes nothing
