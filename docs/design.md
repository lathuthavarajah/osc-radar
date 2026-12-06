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
2. **Maintainer**: the author association is `OWNER`, `MEMBER` or `COLLABORATOR`; the author is a public member of the owning organization; the company field on their profile names the organization (for example, `@stablyai`); or they have merged pull requests in the repository.
3. **Returning**: the author association is `CONTRIBUTOR`.
4. **First-timer**: the author association is `NONE`, `FIRST_TIME_CONTRIBUTOR` or `FIRST_TIMER`.

GitHub reports staff who keep their organization membership private as `CONTRIBUTOR` or `NONE`, and many staff leave their profile blank. Merging a pull request requires write access, so for every author still counted as outside, osc-radar opens up to three of their recent merged pull requests and records who merged them. Anyone seen merging is treated as staff. On `inngest/inngest`, this moved the outside share from 62% to 2%: the top "outside" contributors were employees with blank profiles who merge their own work. The check costs one request per pull request opened, and responses are cached.

## Repository report

The report is built from the last N closed pull requests (500 by default) and includes:

- Merged and closed counts for each class.
- The outside share: the fraction of merged human pull requests written by returning contributors and first-timers.
- The first-timer merge rate, which shows how hard it is to land a first pull request.
- The top outside contributors, ranked by merged pull requests.

## Issue ranking

An issue is a candidate when it is open, unassigned, was opened by a person rather than a bot, and no pull request is working on it. Bot-opened issues, such as Renovate's dependency dashboard, are dropped before any timeline is fetched. A pull request counts as working on an issue when it cross-references the issue and is still open or already merged, or when it is linked through the issue's development sidebar. Pull requests that were closed without merging do not count as a claim, but they are recorded, since an abandoned attempt is worth knowing about.

Each candidate starts at 10 points and is adjusted for:

- **Size**: `size/*` labels when the repository uses them. Otherwise, the body length is compared to the median body length of the repository's open issues, because some projects write short issues and others write long ones. Feature requests are bumped up one size.
- **Platform**: `os:*` and `mobile` labels compared against the platform passed with `--os`, which defaults to the current operating system.
- **Self-fixers**: issues opened by maintainers, or by outside contributors with three or more merged pull requests in the sample, rank lower, because those authors usually fix their own reports.
- **Labels**: `good first issue` and `help wanted` add points; labels such as `question`, `duplicate` and `waiting-user-response` remove them.
- **History**: abandoned pull requests and long discussions remove a point each.
- **Offers**: a comment from a person volunteering to work on the issue ("i'd like to work on this", "can i take this", "assign me") removes 4 points if it is under 30 days old. Older offers with no pull request since remove 1 point, because most of them were dropped. Offers are matched in the first 200 characters of a comment, read from the same timeline used for claims, so they cost no extra requests. An offer lowers the score but never hides the issue.
- **Age**: issues under two hours old, which may still be in triage, and issues over 90 days old lose points.

Every adjustment is reported as a reason, so the ranking can be checked rather than trusted.

## Rate limits

A full issue scan makes one timeline request per issue. Responses are cached in SQLite, keyed by URL and ETag, and later runs send conditional requests. GitHub does not count an authenticated `304 Not Modified` against the rate limit, so repeat scans only pay for what has changed.

Timelines are fetched in batches of 32. Before each batch, the scan checks the `X-RateLimit-Remaining` value from the latest response and stops if 50 or fewer requests remain, leaving room for other tools that share the token. If GitHub reports the limit exhausted partway through a batch, the scan also stops. In both cases the issues that were checked are still ranked, and the report says how many older issues were skipped and when the limit resets.

If profile lookups for the contributor report hit the limit, the report is built from the profiles that were fetched, with a warning that some private staff may be counted as outside contributors.
