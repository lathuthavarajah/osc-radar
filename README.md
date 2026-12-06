# have fun contributing!

issue - i personally found it hard know if a company's open source repos actually merge prs from external people and if whatever open issues there are were unclaimed.

solution - built osc-radar to read a repo's recent prs and show how often first time contributors get merged and list what unclaimed issues ranked based on if they're a good pick



`osc-radar` (open source contribution radar) looks at a GitHub repository or organization and answers the questions you would otherwise answer by clicking through hundreds of pull requests:

- Does this project actually merge pull requests from people outside the company?
- How do first-time contributors fare compared to returning ones?
- Which open issues have nobody working on them yet?
- Which of those are small enough, and testable on my machine?

## Status

v0.1.0. Everything in [docs/design.md](docs/design.md) works: the `repo`, `issues` and `org` commands, the response cache, rate limit budgeting, and the MCP server. See [docs/roadmap.md](docs/roadmap.md) for how it was built.

## Install

Download a binary for macOS, Linux or Windows from the [latest release](https://github.com/lathuthavarajah/osc-radar/releases/latest), or build it with Go:

```sh
go install github.com/lathuthavarajah/osc-radar/cmd/osc-radar@latest
```

Check the install with `osc-radar version`.

## Usage

### How open is a repository?

```
$ osc-radar repo stablyai/orca
stablyai/orca  (last 500 closed prs)

class        authors  merged/closed  merge rate
maintainer   5        268/279        96%
returning    46       144/173        83%
first-timer  7        0/7            0%
bot          3        39/41          95%

outside share of merged human prs: 35%
first-timer merge rate: 0%
```

In this example, returning contributors get most of their pull requests merged, but none of the recent first-timers did. Once you have landed one pull request you are effectively in; the first one is the hard part.

| Flag | Default | Description |
|---|---|---|
| `--limit` | 500 | Number of closed pull requests to sample |
| `--top` | 10 | Number of outside contributors to list |
| `--json` | off | Print the report as JSON |

### Which issues should I pick up?

```
$ osc-radar issues infisical/infisical --limit 150 --top 4
infisical/infisical  (newest 150 open issues: 5 assigned, 94 with a pr, 0 from bots, 51 unclaimed)

score  size  issue  title
12     s     #9052  Add a VM sandbox guide for Agent Vault using smolvm
                    +2 small (guessed from length)
12     xs    #8442  infisical login -i with 2FA verification does not send e-mail with co…
                    +3 extra small (guessed from length), -1 @DavidNongAng offered to work on it 60 days ago, no pr since
12     s     #8441  cant  paste the token from the browser into login
                    +2 small (guessed from length)
11     s     #8897  frontend(auth): Mfa.tsx does not clear temporary MFA token before ini…
                    +2 small (guessed from length), -1 2 abandoned prs
```

Issues that are assigned, already have an open or merged pull request, or were opened by a bot (such as a dependency dashboard) are left out. The rest are ranked by size, whether you can test them on your platform, whether their author usually fixes their own issues, and whether someone has commented that they'll work on it. Each line lists the reasons behind its score.

| Flag | Default | Description |
|---|---|---|
| `--limit` | 300 | Number of newest open issues to check |
| `--prs` | 300 | Number of closed pull requests to sample when spotting maintainers and regular contributors |
| `--top` | 15 | Number of issues to list |
| `--os` | current OS | Platform you can test on: `macos`, `linux` or `windows` |
| `--json` | off | Print the ranked issues as JSON |

Each open issue costs one request to check its timeline, so the first `--limit 300` scan of a repository uses about 300 of your 5,000 hourly requests.

### Which of a company's repositories are worth it?

```
$ osc-radar org supabase --repos 6 --limit 100
supabase  (6 active repos, up to 100 closed prs each)

repo                     stars   merged  outside share  returning merged  first-timers merged
supabase/supabase        115867  76      45%            34                0/0
supabase/cli             2477    42      14%            6                 0/3
supabase/postgres        1811    59      10%            6                 0/0
supabase/slim-services   10      10      10%            1                 0/0
supabase/supabase-go     16      100     0%             0                 0/0
supabase/supabase-swift  1313    82      0%             0                 0/0
```

`org` runs the repository report on an organization's (or user's) most recently pushed public repositories, skipping archived repositories and forks, and sorts them by how open they are to outside contributors. Repositories with pull requests turned off, which is common for mirrors of private code, show `prs off`:

```
$ osc-radar org whopio --repos 4
whopio  (4 active repos, up to 200 closed prs each)

repo                    stars  merged  outside share  returning merged  first-timers merged
whopio/whop-mcp-server  5      200     0%             0                 0/0
whopio/whopsdk-swift    0      0       prs off        0                 0/0
whopio/whopsdk-python   9      0       prs off        0                 0/0
whopio/whopsdk-go       0      0       prs off        0                 0/0
```

| Flag | Default | Description |
|---|---|---|
| `--repos` | 10 | Number of most recently pushed repositories to report on |
| `--days` | 90 | Skip repositories with no push in this many days |
| `--limit` | 200 | Number of closed pull requests to sample per repository |
| `--json` | off | Print the summary as JSON |

### Use it from a coding agent

`osc-radar mcp` serves the same reports as MCP tools over stdio, so an agent such as Claude Code, Cursor or omp can answer "what should I contribute to this week?" itself. Add it to your client's MCP config:

```json
{
  "mcpServers": {
    "osc-radar": {
      "command": "osc-radar",
      "args": ["mcp"]
    }
  }
}
```

| Tool | Arguments | Returns |
|---|---|---|
| `repo_report` | `repo`, optional `limit`, `top` | The same report as `osc-radar repo` |
| `unclaimed_issues` | `repo`, optional `limit`, `top`, `os` | Ranked unclaimed issues with reasons; issue bodies are cut to 600 characters |
| `org_report` | `owner`, optional `repos`, `days`, `limit` | The same summary as `osc-radar org` |

All three tools are read-only. The first scan of a busy repository can take up to a minute, so give the server a generous timeout if your client has one.

### Caching

Responses are cached in `osc-radar/cache.db` under your user cache directory, and later runs send conditional requests. GitHub does not count a "not modified" answer against your rate limit, so a repeat scan of the same repository is much cheaper: on `stablyai/orca`, a second `issues` run cost 23 requests instead of 249. Each run prints its request count to stderr. Pass `--no-cache` to skip the cache.

If your rate limit gets low, `issues` stops early instead of failing. It keeps 50 requests in reserve, ranks the issues it managed to check, and tells you how many older issues it skipped and when the limit resets.

### Authentication

The token is read from `GITHUB_TOKEN`, then `GH_TOKEN`, then a logged-in `gh` CLI. Without a token, GitHub allows only 60 requests per hour, which is not enough for a full scan.

### Limitations

Staff are recognized by GitHub's author association, public organization membership, the company on their profile, or having merged pull requests in the repository. Staff who do none of these, such as a new hire whose work is always merged by someone else, still count as outside contributors, so check the top of the contributor list before trusting the outside share.

## License

MIT
