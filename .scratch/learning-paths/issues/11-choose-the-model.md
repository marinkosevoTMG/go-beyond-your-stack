# 11: Choose the model

**What to build:** Two small models from two vendors, both supporting structured output, are run on the same handful of goal texts with a real key. One becomes the documented default.

**Blocked by:** 08

**Status:** open

Spec: `../spec.md`

- [ ] Candidates are picked from the provider's current model list, not from memory
- [ ] Both are run on the same five or six goal texts; proposals and response times are compared
- [ ] The pick and the reason are recorded in the work log, and the "LLM used in the agent feature" row is filled in
- [ ] The README names the model setting and says that the goal text is sent to the provider when the LLM is on
- [ ] The result of the manual check with a real key is reported as observed; the key appears in no file, log or commit
