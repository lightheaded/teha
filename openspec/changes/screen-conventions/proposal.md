# Screen conventions: one way to find, add and finish a task

## Why

The household starts to use teha for its daily lists, and the partner did not
ask for a new tool. A person who opens teha for the first time must find each
thing at once, and each gesture must do the same thing in each place. teha
grew screen by screen, and nobody wrote down the conventions that hold the
screens together. Each place where two screens disagree costs a moment of
doubt in a shop or on the sofa.

## What changes

**Before.** The conventions are in the code and in the screenshots. Some
keys, gestures, words and orders differ between screens and between clients.

**After.** The conventions are specs, and each screen obeys them.

- **The frame.** A sidebar on the left holds the fixed views (Inbox, Today,
  Upcoming), then the saved views, then the projects as a tree. The main area
  shows one view. A task opens in a detail sheet over the view and never
  replaces it. On the phone, the sidebar is a drawer, and the detail sheet
  rises from the bottom.
- **The task row.** A round check box on the left, with a ring in the color of
  the priority. The title on the first line. A second line, in small type,
  holds the date, the repeat sign, the count of sub-tasks and comments, and
  the project when the view holds more than one. Nothing else on the row. A
  tap on the box completes the task with a short sound and an Undo bar. A tap
  anywhere else opens the detail sheet.
- **Add a task.** One field and one line of text. It is at the end of each
  list and behind one key or one button in each view. The words that the
  parser understands get a color in the text as the person types, and the
  field shows the result before `Enter`. A new task lands in the view and the
  project where the person added it.
- **The detail sheet.** The title and the description at the top. Then one
  row per field: project and section, date, priority, labels, reminder,
  assignee. Then the sub-tasks with an add field. Then the comments. Each
  field changes in place.
- **Gestures on the phone.** A swipe to the right completes. A swipe to the
  left opens the date picker. A long press starts a selection. A drag with the
  handle reorders.
- **The keyboard on the web.** One key for each frequent action, with no
  modifier: add, search, complete, date, priority, move, select. A `g`
  followed by a letter goes to a fixed view. `?` lists every key. The list of
  keys is in the spec, and a screen that adds a key changes the spec.
- **Words.** One word for one thing in every client: Inbox, Today, Upcoming,
  Project, Section, Sub-task, Label, View, Priority, Comment, Chore. A button
  says what it does with a verb.
- An audit walks each screen of the web app and of the Android app against
  these conventions, with screenshots of teha only. Each difference becomes a
  fix in this change, or a task of the change that owns that screen.

## Clients

The web app (with the macOS shell that hosts it) and Android.

## Out of scope

- A new feature. This change only aligns the screens that exist.
- A new look. The colors, the type and the icons of teha stay as they are.

## Specs

- New: `app-frame`, `task-row`, `quick-add`, `task-detail`, `gestures`,
  `keyboard` and `vocabulary`, as teha works today, plus the changes of the
  audit.
