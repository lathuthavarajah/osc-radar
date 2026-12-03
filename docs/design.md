# design

## problem

picking an open source project to contribute to is mostly guesswork. star counts don't tell you whether maintainers merge outside PRs, and the issue list doesn't tell you which issues already have someone on them. answering both by hand takes an afternoon per repo.

## commands

| command | answers |
|---|---|
| `osc-radar repo <owner/name>` | how open is this repo to outside contributors |
| `osc-radar issues <owner/name>` | which open issues are unclaimed, ranked |
| `osc-radar org <owner>` | the above across an org's active repos |
| `osc-radar mcp` | the same data as an mcp server for coding agents |

every command takes `--json`.

## contributor classes

each closed PR author lands in exactly one class, checked in this order:

1. **bot**: account type `Bot`, or a login ending in `[bot]`
2. **maintainer**: author association `OWNER`, `MEMBER` or `COLLABORATOR`, a public member of the owning org, or a profile company that names the org (`@stablyai`)
3. **returning**: author association `CONTRIBUTOR`
4. **first-timer**: `NONE`, `FIRST_TIME_CONTRIBUTOR` or `FIRST_TIMER`

github reports staff who keep their org membership private as `CONTRIBUTOR` or `NONE`, which is why the profile company check exists. it isn't perfect, so the report lists the top outside authors and lets you eyeball them.

## repo report

from the last N closed PRs (default 500):

- merged / closed per class
- outside share of merged human PRs (returning + first-timer)
- first-timer merge rate, the number that tells you how hard the first PR is
- top outside contributors by merged PRs

## issue ranking

an issue is a candidate when it's open, unassigned, and has no cross-referenced PR in its timeline. candidates are scored on:

- **size**: `size/*` labels when the repo has them, otherwise body length and title wording
- **platform**: `os:*` labels against the current os
- **self-fixers**: authors who usually open their own PR within a day get pushed down, since they'll likely fix it themselves
- **age**: fresh issues get claimed fast on busy repos, so very old ones and very new ones both lose a little

## rate limits

a full issue scan is one timeline request per issue. responses get cached in sqlite keyed by url and etag, so reruns only pay for what changed, and `X-RateLimit-Remaining` is checked before each batch so a scan stops cleanly instead of failing halfway.
