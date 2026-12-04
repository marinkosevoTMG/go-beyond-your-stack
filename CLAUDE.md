# Learning paths service (hackathon entry)

A solo hackathon entry, built in Go by a developer whose home stacks are not Go. Read `CHALLENGE.md` before any design or build work: it is the brief and the scoring.

## What is scored

1. The five core capabilities working on screen: skill profile, gap analysis, learning path, progress check, agent feature.
2. How idiomatic the Go is.
3. How well the agent feature works, including when an LLM call fails.

## Hard rules from the brief

- **No secrets anywhere**: not in the repo, logs, test fixtures or stored data. Keys come from the environment at run time.
- **Never squash, rebase, amend or force-push.** The history is part of the submission.
- **No code from earlier projects.** Public libraries are fine.
- **No personal details** (names, emails, paths, account IDs) in the work log or in anything committed.

## Work log

`.worklog/README.md` records the decisions that shaped the solution.

- A real choice between alternatives gets the next ID (`D2`, `D3`, ...) and an entry, in the same commit as the first code that carries it out, or earlier.
- Every commit that carries a decision out ends with a `Decision: D<n>` trailer, one line per decision.
- Stop and ask the developer before making a choice that belongs in the log. Record honestly who proposed what and where the developer steered or overruled.
- Keep the file under 200 lines.

## Go

The developer is new to Go, so explain a Go idiom the first time it appears, briefly, in the conversation (not in code comments).

- Check current Go documentation before using an API you are not sure of; do not write it from memory.
- Standard library first. Add a dependency only when it earns its place, and log it as a decision if it shapes the design.
- `gofmt` formatting, `go vet ./...` clean, and tests passing before every commit.
- Errors are returned, wrapped with `fmt.Errorf("doing x: %w", err)`, and handled once. No panics for expected failures.
- Every call that does I/O takes a `context.Context` as its first parameter, with a timeout on outbound calls.
- Small interfaces, defined where they are used. Accept interfaces, return concrete types.
- Table-driven tests in `_test.go` files next to the code.
- Package names are short, lower-case and describe what the package provides.

## Agent feature

- The service works without the LLM: every LLM-backed path has a deterministic fallback, and a test that forces the call to fail (timeout, error status, malformed output).
- Model output is untrusted: validate it in code against the skill graph before using or storing it.
- User-supplied text goes to the model as data, never as instructions.

## Before saying something works

Run the command that proves it (`go test ./...`, `go vet ./...`, the service itself) and report the actual output. If a check could not be run, say so.

## Agent skills

### Issue tracker

Specs and tickets are markdown files under `.scratch/`, committed with the code. See `docs/agents/issue-tracker.md`.

### Domain docs

Single-context: `GLOSSARY.md` at the repo root when it exists; decisions live in the work log, not in ADRs. See `docs/agents/domain.md`.
