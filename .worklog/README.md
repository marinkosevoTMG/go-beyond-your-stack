# Work log

Record the decisions that shaped your solution, and why you made them. Pick real choices you had to weigh, not every small step. Judges and reviewers read this alongside your code, demo and agent files.

Keep it short: a few lines per field is enough. Don't put your name or other personal details in this file.

## Linking decisions to your git history

Every decision must be traceable in your commits. Follow these three rules:

1. **Give each decision an ID**: `D1`, `D2`, `D3`, and so on, in the order you make them.
2. **Log it when you make it.** Add the entry to this file in the same commit as the first code that carries the decision out, or in an earlier commit. Don't write the log at the end.
3. **Tag every commit that carries the decision out** with a trailer on the last line of the commit message:

   ```
   Add retry wrapper for outbound HTTP calls

   Decision: D4
   ```

   A commit that carries out more than one decision gets one trailer line per decision.

Don't squash, rebase or force-push your history, because that removes the link between this log and your code.

Check your links before you submit:

```
git log --grep="Decision: D4" --oneline
git log --oneline -- .worklog/README.md
```

The first command should list the commits for that decision. The second should show this file growing over the five days, not appearing in one commit at the end.

## About your build

| | |
|---|---|
| Stack you built in | Go 1.27 |
| Interface (API, CLI, UI, other) | Not decided yet |
| Coding agent(s) and model(s) | Claude Code with Claude Fable 5.2 |
| LLM used in the agent feature | Not decided yet |
| Extensions built, if any | None yet |

## Decisions

Each decision uses the same fields as D1.

### D1. Build in Go

- **When:** day 1
- **Area:** architecture
- **Context:** the assigned stacks were Java, Kotlin and Go, all in the medium tier and all new to me. The kit scores every entry the same way, so the choice came down to which stack gives the best chance of idiomatic code and a robust agent feature in five days.
- **Options considered:** Go; Kotlin (sealed classes and exhaustive `when` suit the progress states, but Gradle and a framework choice add setup); Java (JDK already installed, but the most verbose and usually means Spring Boot).
- **Choice:** Go.
- **Why:** one canonical style enforced by `gofmt` and `go vet`, so "idiomatic" can be checked by tools rather than by my untrained eye; the standard library covers HTTP and JSON; explicit errors and `context` timeouts fit the "LLM call fails" case; one binary makes the local run simple. Trade-off: no sealed types, so exhaustive handling of step states needs a linter or tests instead of the compiler.
- **Agent's role:** I asked the agent to review the kit and recommend a stack. It recommended Go. Before accepting, I asked whether the scoring favours any of the three; it found nothing in the kit that does, and I chose Go. The agent installed the toolchain and set up the repository and hooks.
- **Commits:** the first commit, tagged `Decision: D1`
- **Looking back:** to be written at the end.

## Anything else

Optional: known limitations, shortcuts you took because of the five-day window, or what you'd build next.
