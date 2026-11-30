# Instant push on Android

## Why

The browser hears about a change in about a second, through Web Push. The
Android app has no push transport. It syncs every fifteen minutes, or later
when the system saves the battery. The household shops with two phones on one
list, and both people tick items in the same shop. An item
that the other person took a minute ago is still on the list, and it is bought
twice. A reminder or a chore round also arrives late, or after the moment
passed.

## What changes

**Before.** The phone learns of a change at its next sync. The app says
nothing about how old its list is.

**After.**

- The app registers with a UnifiedPush distributor on the phone. The server
  sends a small wake-up when a row changes that this account can see. The app
  then syncs at once, so the list is current in about a second while the phone
  has a network.
- A reminder, an assignment, a comment and a chore round arrive as a
  notification at their time, also when the app is closed.
- **Settings › Notifications** shows the state in words: the name of the
  distributor and the time of the last push, or "No push: the list updates
  every 15 minutes" with a button that explains how to install a distributor.
- With no distributor the app works as it does today. Nothing breaks.
- The wake-up holds no task text. It holds a version number, and the app reads
  the content over the normal, authenticated sync.

The server gets the address of a push server in its configuration. Which push
server a household runs is managed outside this repository.

## Clients

Android and the server. The web app keeps Web Push.

## Out of scope

- Firebase Cloud Messaging. The app ships outside the Play Store, and a Google
  dependency is what this project avoids.
- A retry queue for an event notification. The backlog line stays.
- A version number per account in the event stream.

## Specs

- New: `android-push`.
- Changed: `notifications` (written by `chore-rounds`, or here if this change
  comes first).
