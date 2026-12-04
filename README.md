# Go beyond your stack: learning paths

A service that stores a developer's skill profile and goal, finds the skills missing for that goal, builds a learning path to them and tracks progress along it.

**Stack: Go** (1.27).

The challenge brief is in [`CHALLENGE.md`](CHALLENGE.md), the skill graph in [`skills.json`](skills.json) and the decisions in the [work log](.worklog/README.md).

## Run it locally

Nothing runs yet. This section is filled in with the first working command.

## Development

After cloning, turn on the repository's git hooks once:

```
git config core.hooksPath .githooks
```

- `pre-commit` blocks unformatted Go, `go vet` failures and secrets (needs [gitleaks](https://github.com/gitleaks/gitleaks)).
- `commit-msg` checks that every `Decision: D<n>` trailer names a decision in the work log.
