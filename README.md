# osc-radar

find open source issues actually worth picking up.

`osc-radar` (open source contribution radar) looks at a GitHub repo or org and answers the questions you'd otherwise answer by clicking through hundreds of PRs:

- does this project actually merge PRs from people outside the company?
- how do first-time contributors fare compared to returning ones?
- which open issues have nobody working on them yet?
- which of those are small enough, and testable on my machine?

## status

early. see [docs/design.md](docs/design.md) for what's planned and [docs/roadmap.md](docs/roadmap.md) for the order it's getting built in.

## usage

```sh
osc-radar repo stablyai/orca
```

auth comes from `GITHUB_TOKEN`, `GH_TOKEN`, or a logged-in `gh` cli. without a token github caps you at 60 requests an hour, which isn't enough for a real scan.

## license

MIT
