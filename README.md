# osc-radar

find open source issues actually worth picking up.

`osc-radar` (open source contribution radar) looks at a GitHub repo or org and answers the questions you'd otherwise answer by clicking through hundreds of PRs:

- does this project actually merge PRs from people outside the company?
- how do first-time contributors fare compared to returning ones?
- which open issues have nobody working on them yet?
- which of those are small enough, and testable on my machine?

## status

early. see [docs/design.md](docs/design.md) for what's planned and [docs/roadmap.md](docs/roadmap.md) for the order it's getting built in.

## install

```sh
go install github.com/lathuthavarajah/osc-radar/cmd/osc-radar@latest
```

## usage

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

read it as: once you've landed one pr here you're basically in, but the first one is hard.

flags: `--limit` (closed prs to sample, default 500), `--top` (outside contributors to list), `--json`.

auth comes from `GITHUB_TOKEN`, `GH_TOKEN`, or a logged-in `gh` cli. without a token github caps you at 60 requests an hour, which isn't enough for a real scan.

staff who hide their org membership and leave the company field blank on their profile still show up as outside contributors, so sanity check the top of the list.

## license

MIT
