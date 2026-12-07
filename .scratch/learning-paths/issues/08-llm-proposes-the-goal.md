# 08: LLM proposes the goal

**What to build:** With the LLM on, the free-text box sends the goal text to the provider and shows the model's proposal for review, checked against the skill graph. The Review page also shows what the keyword matcher alone would have found.

**Blocked by:** 07

**Status:** resolved

Spec: `../spec.md`

- [x] The LLM is off unless the mode is on and a key and a model are set in the environment; the mode in effect is shown on every page
- [x] Request fields for structured output, and for refusing providers that cannot honour it, are taken from the provider's current documentation, which is cited in the commit message
- [x] The goal text travels as data in its own message; the profile is never sent
- [x] One call per submission, no retry, a timeout on the whole call and a cap on the bytes read from the response
- [x] Unknown skill IDs, duplicates and out-of-range levels are discarded; the Review page shows how many
- [x] The Review page shows "LLM" as the source and the skills the matcher alone would have found
- [x] A goal text containing instructions changes nothing but the proposal
- [x] One log line per call with model, outcome, duration and token counts; the key, the goal text and the raw output are never logged, and a test checks this
- [x] Tests use a local stand-in for the provider; the real provider is never called in tests
- [x] Work log entry D6 (agent feature) is added in this ticket's commits
