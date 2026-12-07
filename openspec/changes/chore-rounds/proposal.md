# Chore rounds: a chore that is never overdue

## Why

A chore is a repeating task with a due date today. The
household's own history shows what that model does: people move a repeating
chore forward much more often than they complete it. A due date
on a chore is a promise that nobody made, and the overdue list is the
punishment for it. The owner also does not open the app to look, so the list
does not even remind.

## What changes

**Before.** "Change the filters every 3 months" has a due date. On that day it
is in Today. On the next day it is overdue, and it stays red until a person
completes it or moves it.

**After.** A task can be a chore. A chore has an interval and no due date.

- Its row says when it was last done and how often it is wanted: "Last done 5
  weeks ago · every 4 weeks". The color grows from calm to warm as the time
  goes past the interval. It never appears in Overdue.
- A project has a **round**: a day of the week and a time, for example
  Saturday 10:00. At the round, each member of the project gets one
  notification that lists the chores that are due, the one that waited longest
  first. A chore is due when the time since it was last done is the interval
  or more.
- Each line of the notification, and each row, has two actions. **Done**
  records a completion now, by this person. **Skip this round** takes the
  chore out of this round only, and the next round lists it again. There is no
  date to pick.
- A chore that is not due is in a quiet group at the end of the list, with the
  date when it becomes due.
- The detail sheet shows the history of the chore: who did it, and when.
- Quick add reads `chore every 4 weeks`. A repeating task changes into a chore
  and back in the detail sheet, and it keeps its history.

## Clients

Web, Android and MCP. The command line lists and completes a chore. The macOS
shell hosts the web app.

The nudge is the point of this change, because the owner does not open the
app to look. So the phone does not wait for a push transport: it holds the
round and the chores after a sync, and it fires the round as a local
notification at the time, with no network. The browser gets it through Web
Push. `instant-android-push` later makes the list in that notification
current to the second.

## Out of scope

- A rotation that assigns the chore to each person in turn.
- Points, streaks and scores.
- A round per chore. One round per project is the point: one nudge, not seven.
- A change to a repeating task that is not a chore.

## Specs

- New: `chores`.
- New: `recurrence`, as it works today, because this change touches it.
- New: `notifications`, as it works today (the reminder, the assignment and
  the comment), plus the round.
