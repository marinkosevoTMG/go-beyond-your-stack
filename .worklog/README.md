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
| Interface (API, CLI, UI, other) | UI, server-rendered HTML |
| Coding agent(s) and model(s) | Claude Code with Claude Fable 5.2. The plan was reviewed once by a panel of four models (Grok, Claude Opus, Claude Fable, GPT). The look was drafted in Claude Design from a prompt the agent wrote (I chose blue and yellow); the agent adapted it to the templates |
| LLM used in the agent feature | `anthropic/claude-haiku-5.5` through OpenRouter (D6) |
| Extensions built, if any | None |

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
- **Looking back:** Go held up. `gofmt`, `go vet` and the race detector did the checking I could not do by eye, and the service has no dependencies. I leaned on the agent to explain each idiom as it appeared, and on an independent review at the end to judge how idiomatic the result is; it found no real bug and five small points, four of which were fixed.

### D2. A server-rendered UI

- **When:** day 1
- **Area:** interface
- **Context:** any interface is allowed, but all five capabilities must be shown in a three-minute screen recording, and they must be built in Go.
- **Options considered:** HTTP API only; command line; HTML rendered by Go with the standard library; a separate frontend in a stack I know.
- **Choice:** HTML rendered by Go (`net/http`, `html/template`), forms that post and redirect, no client-side logic.
- **Why:** a page per capability is the easiest thing to judge in a video, and keeping every capability in Go respects the stack rule. Styling comes last and changes only templates and one stylesheet.
- **Agent's role:** I said I wanted a UI before the agent asked. The agent proposed the standard-library approach; I accepted it.
- **Commits:** tagged `Decision: D2`
- **Looking back:** Right for the video: one page per capability. Keeping the pages plain made the design pass on day 5 cheap; only templates and one stylesheet changed, and three test assertions followed the new markup.

### D3. Data model: four levels, one goal shape, "done" worked out from the profile

- **When:** day 1
- **Area:** domain model
- **Context:** the skill graph has only IDs, names and parents: no roles, levels or prerequisites. Gap, path and progress all compare levels, so this had to be settled first.
- **Options considered:** level scales of three to five steps; separate types for role, project and stack goals; a stored "done" flag per step.
- **Choice:** four levels (none, basic, working, advanced), years of experience stored apart; every goal is a kind, a label and a list of skill and target level; a step is done when the held level reaches the target, and marking it done raises the level in the profile.
- **Why:** one goal shape means the gap and path code never cares where a goal came from. With no stored flag, a rebuilt path gets finished steps right by itself and a raised target reopens the step.
- **Agent's role:** the panel said this was the weak point of my plan and proposed the single goal shape and the derived "done". The agent suggested four levels and put each point to me; I agreed to each.
- **Commits:** tagged `Decision: D3`
- **Looking back:** Working out "done" from the profile paid off when the change view was built: there was no stored state to keep in step. One rule had to be tightened while building it: a step counts as reopened only when it was done and the target rose above the held level.

### D4. One JSON file as storage

- **When:** day 1
- **Area:** storage
- **Context:** profiles and goals must survive a restart; the data is a handful of demo users.
- **Options considered:** memory only; one JSON file; SQLite.
- **Choice:** one JSON file, written to a temporary file and renamed into place, behind small interfaces declared by the code that uses it.
- **Why:** I asked whether SQLite would score more. It would not: storage is not scored, and it would add a driver dependency and more code for a Go beginner to get wrong. The file needs only the standard library, and the interfaces leave the door open for a database.
- **Agent's role:** the panel and the agent both recommended the file. I questioned it, then agreed.
- **Commits:** tagged `Decision: D4`
- **Looking back:** Enough for this size. The gap was in testing, not design: a test of the store under concurrent use was added only on day 5, after a review pointed out it was missing.

### D5. Path rules: fixed order, parents suggested, no estimates

- **When:** day 1
- **Area:** learning path
- **Context:** the graph's parent links are a grouping, not proven prerequisites (Jira sits under Project Management, Azure under DevOps), and it has no learning material.
- **Options considered:** links or LLM-written study notes per step; effort estimates; credit for related skills; parents as automatic requirements.
- **Choice:** a step is a skill, a target level, an order and a reason. Order is by depth in the graph, then name. A missing parent is suggested, never added on its own. No links, notes, estimates or related-skill credit.
- **Why:** nothing in the data backs an estimate or a claim that one skill transfers to another, and an LLM invents links that code cannot check. A fixed order keeps the path stable and testable.
- **Agent's role:** the agent first suggested effort estimates; the panel argued against them and the agent reversed its advice. I asked about links and citations and accepted the reasons against. I chose "suggest, don't force" for parents.
- **Commits:** tagged `Decision: D5`
- **Looking back:** Kept as decided. The cost is a plain path: a step has no learning material, which is the first thing I would add, from a source that code can check.

### D6. Agent feature: the LLM proposes, the developer confirms, code decides

- **When:** day 1
- **Area:** agent feature
- **Context:** the feature must change the experience and must hold up when the LLM call fails. A judge may run the service without a key.
- **Options considered:** LLM for path ordering, explanations or study notes; a role picker as the only fallback; applying the model's answer directly; rejecting an answer with any invalid skill.
- **Choice:** the developer types a goal in free text; the LLM (through OpenRouter, a model with structured output) proposes skills and levels; code checks them against the graph, keeps the valid ones and says how many were dropped; the developer confirms before anything is saved. Without the LLM the same box uses a keyword matcher, next to a catalogue of goals. The profile is never sent to the model.
- **Why:** free text is where a fixed list fails and a language model helps. Confirmation keeps the model from changing a path on its own and doubles as the add-and-remove step of the gap analysis.
- **Agent's role:** the agent guessed the free-text idea and it matched mine. I chose OpenRouter and insisted on structured output. The panel proposed the keyword matcher on the same box and one member the confirm step; I accepted both.
- **Model (day 4):** `anthropic/claude-haiku-5.5` and `openai/gpt-5.4-mini` were run on the same six goal texts, one of them a prompt injection. Both accepted the answer schema and answered in under 3 seconds. Haiku kept "advanced" for the skill a goal centres on and answered the injection with an empty list; GPT marked most named skills advanced and invented a goal. Haiku uses about twice the prompt tokens. The agent ran the comparison and recommended Haiku; I agreed. Both invented skills for a vague text, so the instruction now asks for an empty list in that case.
- **Commits:** tagged `Decision: D6`
- **Looking back:** The plan slipped: nothing was built on days 2 and 3, so the planned extension (a profile from pasted text) was dropped. The strict schema listing all 100 skill IDs was a risk until day 4, when both models accepted it. A text with no skill in it made both models invent some; one sentence in the instruction fixed that.

### D7. Failure made visible and real

- **When:** day 1
- **Area:** agent feature, testing
- **Context:** the brief does not say whether failure handling is judged from the video or from the code.
- **Options considered:** tests only; a setting that skips the call; a restart between "works" and "fails" in the video.
- **Choice:** assume both are judged. Every failure kind has a test that forces it. A demo control switches the LLM between on, off and failure kinds while the service runs, and a failure kind sends the real client to a built-in endpoint that returns an error, hangs or answers with garbage.
- **Why:** a skipped call could look faked. Running the real client against something that really misbehaves shows the actual handling, on screen and in tests.
- **Agent's role:** assuming both was my decision. The panel proposed the on-screen source label and the switch; the agent proposed the misbehaving endpoint and the run-time control, and I agreed.
- **Commits:** tagged `Decision: D7`
- **Looking back:** The organisers later confirmed that failure handling is judged from both the video and the code. The control earned its place twice: scripting the recording found a bug in it (it returned to a form's address), and a review on day 5 found three unclear reasons (a rejected key, an empty answer, a failure when the matcher also finds nothing). All four are fixed with tests.

## Anything else

- **When the log was written.** D2 to D7 were all settled on day 1, in a planning session before any code, and logged then. Later choices were added to the entry they belong to (the model under D6) or to the table above (the look).
- **How I worked with the agent.** Plan first: a written spec, then 14 small tickets under `.scratch/`, built one at a time with tests, one commit per ticket. On day 1 I used a private plugin of my own for brainstorming and for the four-model review of the plan; I stopped using it after that and none of its code is in this repository. On day 5 four independent agent reviews (rules, Go idiom, failure handling, the video) ran before submission.
- **The video** was recorded by a script the agent wrote, which drives a browser through the running service with the real LLM call. The captions, the pointer and the click marks are drawn by that script, not by the service.
- **Known limits.** No sign-in: three demo users. Completion is self-assessed. The keyword matcher knows names and a short list of aliases, so it can match an ordinary word ("express", "spring") and misses role names such as "data engineer".
- **Next.** Learning material per step, a profile from pasted text, and sign-in.
