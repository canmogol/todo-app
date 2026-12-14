# To Do — User Stories

High-level stories. Each names who it serves, what they get, and how we'll know it works. Detailed acceptance
criteria go into each feature's `specs/NNN-<slug>/spec.md`.

Priority: **MVP** = needed for the first release · **Later** = after it. Phase refers to `roadmap.md`.

Last updated: 2026-12-14

---

## Personas

| Persona | Who they are | What they care about |
| --- | --- | --- |
| **User** | One person keeping their own list of things to do | Adding an item fast, seeing what is left, finishing and removing items |
| **Contributor** | Works on To Do itself | Fast local builds, deterministic tests, checks that say what's wrong |

## Epic 1 — Manage to-dos through the API

| ID | Story | Acceptance (high level) | Priority | Phase |
| --- | --- | --- | --- | --- |
| US-1.1 | As a user, I want to create a to-do with a title, so that I don't forget it. | `POST` returns the new item with an ID; an empty or too long title is refused with a clear error | MVP | P1 |
| US-1.2 | As a user, I want to list my to-dos, so that I see what is left. | `GET` returns every item in creation order, with its done state | MVP | P1 |
| US-1.3 | As a user, I want to mark a to-do done, so that I see my progress. | The item's done state changes; an unknown ID is a 404 with the error shape | MVP | P1 |
| US-1.4 | As a user, I want to delete a to-do, so that the list holds only what matters. | The item is gone from the list; an unknown ID is a 404 | MVP | P1 |

## Epic 2 — Use To Do in a browser

| ID | Story | Acceptance (high level) | Priority | Phase |
| --- | --- | --- | --- | --- |
| US-2.1 | As a user, I want to see my list in a browser, so that I can check it anywhere. | The page shows every item and its state, an empty list, and API errors as text | MVP | P2 |
| US-2.2 | As a user, I want to add, complete and delete items in the page, so that I don't need another tool. | Each action updates the list; keyboard only works; no accessibility violations | MVP | P2 |

## Epic 3 — Use To Do from a terminal

| ID | Story | Acceptance (high level) | Priority | Phase |
| --- | --- | --- | --- | --- |
| US-3.1 | As a user, I want `add`, `list`, `done` and `rm` commands, so that I can manage my list without leaving the terminal. | Each command calls the API and prints text or `--json`; exit codes 0, 1, 2 as documented | MVP | P3 |
| US-3.2 | As a user, I want to point the CLI at my API, so that it works with the server I run. | A flag and an environment variable set the API URL; a bad URL is a usage error | MVP | P3 |

## Epic 4 — Keep it working

| ID | Story | Acceptance (high level) | Priority | Phase |
| --- | --- | --- | --- | --- |
| US-4.1 | As a contributor, I want every part checked in CI, so that a mistake is found by a tool. | Backend, frontend and CLI jobs run on every PR and must pass | MVP | P0 |
| US-4.2 | As a user, I want my to-dos kept when the server restarts, so that I don't lose them. | A restart keeps every item | Later | P4 |
| US-4.3 | As a contributor, I want the web UI, CLI and API checked against one contract, so that they can't drift apart. | One contract file; each client's tests run against it | MVP | P1 |
