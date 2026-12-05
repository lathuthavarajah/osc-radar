# have fun contributing!

issue - i personally found it hard know if a company's open source repos actually merge prs from external people and if whatever open issues there are were unclaimed.

solution - built osc-radar to read a repo's recent prs and show how often first time contributors get merged and list what unclaimed issues ranked based on if they're a good pick



`osc-radar` (open source contribution radar) looks at a GitHub repository or organization and answers the questions you would otherwise answer by clicking through hundreds of pull requests:

- Does this project actually merge pull requests from people outside the company?
- How do first-time contributors fare compared to returning ones?
- Which open issues have nobody working on them yet?
- Which of those are small enough, and testable on my machine?

## Status

Early. See [docs/design.md](docs/design.md) for what is planned and [docs/roadmap.md](docs/roadmap.md) for the order it is being built in.

## Install

```sh
go install github.com/lathuthavarajah/osc-radar/cmd/osc-radar@latest
```

## Usage

### How open is a repository?

```
$ osc-radar repo stablyai/orca
stablyai/orca  (last 500 closed prs)

class        authors  merged/closed  merge rate
maintainer   5        305/357        85%
returning    30       107/116        92%
first-timer  6        1/6            17%
bot          3        16/21          76%

outside share of merged human prs: 26%
first-timer merge rate: 17%
```

In this example, returning contributors get almost everything merged, but first-timers rarely do. Once you have landed one pull request you are effectively in; the first one is the hard part.

| Flag | Default | Description |
|---|---|---|
| `--limit` | 500 | Number of closed pull requests to sample |
| `--top` | 10 | Number of outside contributors to list |
| `--json` | off | Print the report as JSON |

### Which issues should I pick up?

```
$ osc-radar issues infisical/infisical --limit 150 --top 4
infisical/infisical  (newest 150 open issues: 5 assigned, 91 with a pr, 54 unclaimed)

score  size  issue  title
13     xs    #8442  infisical login -i with 2FA verification does not send e-mail with co…
                    +3 extra small (guessed from length)
12     s     #9052  Add a VM sandbox guide for Agent Vault using smolvm
                    +2 small (guessed from length)
12     s     #8441  cant  paste the token from the browser into login
                    +2 small (guessed from length)
11     s     #8897  frontend(auth): Mfa.tsx does not clear temporary MFA token before ini…
                    +2 small (guessed from length), -1 2 abandoned prs
```

Issues that are assigned or already have an open or merged pull request are left out. The rest are ranked by size, whether you can test them on your platform, and whether their author usually fixes their own issues. Each line lists the reasons behind its score.

| Flag | Default | Description |
|---|---|---|
| `--limit` | 300 | Number of newest open issues to check |
| `--prs` | 300 | Number of closed pull requests to sample when spotting maintainers and regular contributors |
| `--top` | 15 | Number of issues to list |
| `--os` | current OS | Platform you can test on: `macos`, `linux` or `windows` |
| `--json` | off | Print the ranked issues as JSON |

Each open issue costs one request to check its timeline, so the first `--limit 300` scan of a repository uses about 300 of your 5,000 hourly requests.

### Caching

Responses are cached in `osc-radar/cache.db` under your user cache directory, and later runs send conditional requests. GitHub does not count a "not modified" answer against your rate limit, so a repeat scan of the same repository is much cheaper: on `stablyai/orca`, a second `issues` run cost 23 requests instead of 249. Each run prints its request count to stderr. Pass `--no-cache` to skip the cache.

If your rate limit gets low, `issues` stops early instead of failing. It keeps 50 requests in reserve, ranks the issues it managed to check, and tells you how many older issues it skipped and when the limit resets.

### Authentication

The token is read from `GITHUB_TOKEN`, then `GH_TOKEN`, then a logged-in `gh` CLI. Without a token, GitHub allows only 60 requests per hour, which is not enough for a full scan.

### Limitations

Staff who hide their organization membership and leave the company field on their profile blank are still counted as outside contributors. Check the top of the contributor list before trusting the outside share.

## License

MIT
