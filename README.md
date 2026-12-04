# Go beyond your stack: learning paths

A service that stores a developer's skill profile and goal, finds the skills missing for that goal, builds a learning path to them and tracks progress along it.

**Stack: Go** (1.27).

The challenge brief is in [`CHALLENGE.md`](CHALLENGE.md), the skill graph in [`skills.json`](skills.json) and the decisions in the [work log](.worklog/README.md).

## Run it locally

You need Go 1.27 or newer. No API key and no other setup is needed.

```
go run .
```

Then open <http://localhost:8080>. Stop the service with Ctrl+C.

So far the service covers four of the five capabilities. The skill profile holds skills, levels and years of experience. The learning path orders the missing skills into steps with a reason each, and the progress check shows what is done and what comes next; marking a step done raises that skill in the profile. The gap analysis: describe a goal in your own words (a keyword matcher finds the skills you name) or pick one from the catalogue, review it, confirm, and see which skills are missing and which are already met. On the Gap page you can add, remove and re-level the goal's skills. After any change to the goal, the Path page shows what was added, dropped, reopened and kept. The other capabilities are added ticket by ticket; see [`.scratch/learning-paths/issues`](.scratch/learning-paths/issues).

### Settings

All settings come from the environment and have defaults.

| Variable | Default | What it sets |
|---|---|---|
| `LEARNPATH_ADDR` | `localhost:8080` | Where the user interface is served |
| `LEARNPATH_DATA` | `learnpath-data.json` | The file that stores users. It is created on first start with the demo users; delete it to start again |

### Tests

```
go test ./...
```

## Development

After cloning, turn on the repository's git hooks once:

```
git config core.hooksPath .githooks
```

- `pre-commit` blocks unformatted Go, `go vet` failures and secrets (needs [gitleaks](https://github.com/gitleaks/gitleaks)).
- `commit-msg` checks that every `Decision: D<n>` trailer names a decision in the work log.
