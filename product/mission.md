# To Do — Mission

Last updated: 2026-12-14

## Pitch

A small To Do app with a web UI, an HTTP API and a CLI, for one person first.

To Do keeps one person's list of things to do and lets them add, see, finish and remove items from a browser or a
terminal. Both talk to the same HTTP API, so the list is the same wherever it is used. It is small on purpose: few
features, each one tested, so it is also a working example of a project built through specs.

## The problem

- **Lists live in one place only.** A list in a browser tab can't be reached from a terminal, and a terminal tool's
  list can't be reached from a phone's browser.
- **Small apps grow without tests.** A To Do app looks too small to need a process, so its checks come late or never.

## Who it's for

| User | Need |
| --- | --- |
| Single user | Add, list, complete and delete their own to-dos from a browser or a terminal |
| Contributor | A small, fully checked codebase where every feature has a spec and tests |

## The solution

- **One API, two clients.** The HTTP API owns the list; the web UI and the CLI are thin clients over the same
  contract, checked by one shared contract test.
- **Small, tested features.** Each roadmap item is one spec with acceptance criteria that tests prove in CI.

## Not in scope

- Several users, accounts or sharing (single user first; a later phase may add them through a decision).
- Due dates, reminders, tags, priorities, attachments and recurring items (not until a spec adds them).
- Mobile apps and offline sync.
- A hosted service: To Do runs where its user runs it.
