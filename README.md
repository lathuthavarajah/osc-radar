# osc-radar

**[**issue - i personally found it hard know if a company's open source repos actually merge prs from external people and if whatever open issues there are were unclaimed.

solution - built this to read a repo's recent prs and show how often first time contributors get merged and list what unclaimed issues ranked based on if they're a good pick

have fun contributing!**]**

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

### Flags

| Flag | Default | Description |
|---|---|---|
| `--limit` | 500 | Number of closed pull requests to sample |
| `--top` | 10 | Number of outside contributors to list |
| `--json` | off | Print the report as JSON |

### Authentication

The token is read from `GITHUB_TOKEN`, then `GH_TOKEN`, then a logged-in `gh` CLI. Without a token, GitHub allows only 60 requests per hour, which is not enough for a full scan.

### Limitations

Staff who hide their organization membership and leave the company field on their profile blank are still counted as outside contributors. Check the top of the contributor list before trusting the outside share.

## License

MIT
