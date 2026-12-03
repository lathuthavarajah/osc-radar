# Design

## Problem

Choosing an open source project to contribute to is mostly guesswork. Star counts do not tell you whether maintainers merge outside pull requests, and the issue list does not tell you which issues already have someone working on them. Answering both questions by hand takes an afternoon per repository.

## Commands

| Command | Answers |
|---|---|
| `osc-radar repo <owner/name>` | How open is this repository to outside contributors? |
| `osc-radar issues <owner/name>` | Which open issues are unclaimed, ranked by how good a pick they are? |
| `osc-radar org <owner>` | Both of the above across an organization's active repositories |
| `osc-radar mcp` | The same data, served as an MCP server for coding agents |

Every command accepts `--json`.

## Contributor classes

Each closed pull request's author is placed in exactly one class. The checks run in this order:

1. **Bot**: the account type is `Bot`, or the login ends in `[bot]`.
2. **Maintainer**: the author association is `OWNER`, `MEMBER` or `COLLABORATOR`; the author is a public member of the owning organization; or the company field on their profile names the organization (for example, `@stablyai`).
3. **Returning**: the author association is `CONTRIBUTOR`.
4. **First-timer**: the author association is `NONE`, `FIRST_TIME_CONTRIBUTOR` or `FIRST_TIMER`.

GitHub reports staff who keep their organization membership private as `CONTRIBUTOR` or `NONE`, which is why the profile company check exists. It is not perfect, so the report lists the top outside authors for a manual check.

## Repository report

The report is built from the last N closed pull requests (500 by default) and includes:

- Merged and closed counts for each class.
- The outside share: the fraction of merged human pull requests written by returning contributors and first-timers.
- The first-timer merge rate, which shows how hard it is to land a first pull request.
- The top outside contributors, ranked by merged pull requests.

## Issue ranking

An issue is a candidate when it is open, unassigned, and has no cross-referenced pull request in its timeline. Candidates are scored on:

- **Size**: `size/*` labels when the repository uses them; otherwise, body length and title wording.
- **Platform**: `os:*` labels compared against the current operating system.
- **Self-fixers**: issues from authors who usually open their own pull request within a day rank lower, because they will likely fix the issue themselves.
- **Age**: on busy repositories, new issues are claimed quickly, so both very old and very new issues lose a little score.

## Rate limits

A full issue scan makes one timeline request per issue. Responses are cached in SQLite, keyed by URL and ETag, so repeat scans only pay for what has changed. `X-RateLimit-Remaining` is checked before each batch, so a scan stops cleanly instead of failing partway through.
