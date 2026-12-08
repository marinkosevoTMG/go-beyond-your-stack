# Go beyond your stack: learning paths

A service that stores a developer's skill profile and goal, finds the skills missing for that goal, builds a learning path to them and tracks progress along it.

**Stack: Go** (1.27).

The challenge brief is in [`CHALLENGE.md`](CHALLENGE.md), the skill graph in [`skills.json`](skills.json) and the decisions in the [work log](.worklog/README.md).

## Run it locally

You need Go 1.27.4 or newer. No API key and no other setup is needed.

```
go run .
```

Then open <http://localhost:8080>. Stop the service with Ctrl+C.

All five capabilities work:

- **Skill profile.** Each demo user holds skills with a level (basic, working, advanced) and years of experience.
- **Gap analysis.** Describe a goal in your own words, or pick one from the catalogue of roles, projects and stacks. Review the proposed skills, confirm, and see which are missing and which are already met. Skills can be added, removed and re-levelled.
- **Learning path.** The missing skills become ordered steps, each with a reason.
- **Progress check.** Mark a step done, see what comes next, and see what a change to the goal did to the path.
- **Agent feature.** With the LLM on, a language model reads the goal text and proposes the skills and levels it needs, including ones the text only implies. See below.

### The LLM, and what happens without it

The service makes one kind of LLM call: when you submit a goal in free text, the text and the list of skills are sent to a model through [OpenRouter](https://openrouter.ai), and the model answers with skills and levels from that list. Its answer is checked against the skill graph in code, and nothing is saved until you confirm it on the Review page. Your profile is never sent.

**No key is needed.** By default the LLM is off and a keyword matcher finds the skills you name in the text. The same happens whenever the LLM call fails: the page shows the matcher's proposal and says why the LLM was not used. Each page shows the LLM's state at the top. A missing key, a key the provider rejects, a timeout and an unreadable answer each get their own sentence.

To switch the LLM on, set these in your own shell (never in a file in this repository):

```
export LEARNPATH_LLM=on
export OPENROUTER_API_KEY=...        # your own OpenRouter key
export LEARNPATH_LLM_MODEL=anthropic/claude-haiku-5.5
go run .
```

The service was built and checked with `anthropic/claude-haiku-5.5`. Any OpenRouter model that supports structured outputs should work; `openai/gpt-5.4-mini` was also tried.

With the LLM on, the goal text you type is sent to OpenRouter and the model's provider. All demo data in this repository is invented.

### Seeing a failure without a key

Every page has a **demo controls** strip at the top. It shows the LLM's state and switches it while the service runs:

| Mode | What a goal submission does |
|---|---|
| Off | Uses the keyword matcher |
| On | Asks the model through OpenRouter (needs the key and the model) |
| Fail: error status | Sends the real LLM call to a built-in endpoint that answers with an error |
| Fail: no answer in time | Sends it to a built-in endpoint that never answers, until the timeout |
| Fail: unreadable answer | Sends it to a built-in endpoint that answers with text instead of a proposal |

The three fail modes run the same client code as the real call; only the address differs, and nothing leaves your machine. In each case the Review page shows the keyword matcher's proposal and the reason. The strip is open to every visitor, because this is a demo without sign-in, and it resets when the service restarts.

### Settings

All settings come from the environment and have defaults.

| Variable | Default | What it sets |
|---|---|---|
| `LEARNPATH_ADDR` | `localhost:8080` | Where the user interface is served |
| `LEARNPATH_DATA` | `learnpath-data.json` | The file that stores users. It is created on first start with the demo users; delete it to start again |
| `LEARNPATH_LLM` | `off` | The mode the service starts in: `off`, `on`, `fail-status`, `fail-timeout` or `fail-garbage` |
| `OPENROUTER_API_KEY` | none | The key for the LLM call. Without it the LLM stays unused and the page says so |
| `LEARNPATH_LLM_MODEL` | none | The OpenRouter model name. Required when the LLM is on |
| `LEARNPATH_LLM_TIMEOUT` | `10s` | The longest one LLM call may take before the keyword matcher takes over |
| `LEARNPATH_LLM_URL` | OpenRouter's chat completions endpoint | Another OpenAI-compatible endpoint |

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

## How it was built with an agent

The service was built with Claude Code. These files show how:

| File | What it holds |
|---|---|
| [`CLAUDE.md`](CLAUDE.md) | The rules the agent worked under |
| [`.worklog/README.md`](.worklog/README.md) | The decisions, who proposed what, and a look back at each |
| [`.scratch/learning-paths/`](.scratch/learning-paths/) | The spec and the 14 tickets the work was cut into |
| [`docs/agents/`](docs/agents/) | Where the agent finds the tickets and the domain words |
| [`docs/agents/session-log.md`](docs/agents/session-log.md) | A readable copy of the session: what was asked, what was answered, and each tool call. Paths, emails and identifiers are replaced |
| [`.githooks/`](.githooks/) | The checks run on every commit: `gofmt`, `go vet`, a secret scan, and the decision trailer |
