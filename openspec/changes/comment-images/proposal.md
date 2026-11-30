# Images in comments

## Why

The household puts a picture on a task: the label of the right paint, a
screenshot of an order, the part that broke. Many comments carry a file, and most are
images. teha stores no file
at all, so a comment is text only, and the import drops each picture.

## What changes

**Before.** A comment is Markdown text. A Markdown image is drawn as a link.

**After.**

- The comment field takes a file: paste an image, drop it, or pick it with the
  paper clip. On the phone the picker offers the camera and the gallery, and
  the share target takes an image into a new task or into a comment.
- An image shows as a thumbnail in the comment and opens to the full size. Any
  other file shows as its name and its size, and it downloads.
- A file belongs to its comment. Only the people who can see the task can read
  it, the author of the comment can delete it, and it goes when the comment or
  the task is deleted for good.
- Offline, the phone and the browser keep a new file in the outbox and upload
  it with the next sync. A thumbnail that the device saw once stays available
  offline. A full-size file needs the network.
- A file is 25 MB at most, and the server has one cap for all files, which an
  operator sets. A full store refuses an upload with a plain message.
- The files are on the disk beside the database, and the backup guide says how
  to back them up together.

## Clients

Web, Android and MCP (an agent reads the list of files and their addresses,
and attaches a file by path). The command line gets `teha comment --file`.

## Out of scope

- A file on a task without a comment, and a file on a project.
- Reactions.
- A preview of a PDF or a video.
- Object storage. The first store is a folder.
- A remote image inside a note. The content security policy stays as it is.

## Specs

- New: `comments`, as it works today, plus the files.
- New: `attachments`.
