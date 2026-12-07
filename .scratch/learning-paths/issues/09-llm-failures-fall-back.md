# 09: LLM failures fall back

**What to build:** Whatever goes wrong with the LLM call, the developer still gets a usable Review page from the keyword matcher, with the reason shown, within the time limit.

**Blocked by:** 08

**Status:** resolved

Spec: `../spec.md`

- [x] Each of these ends in a Review page whose source is the keyword matcher and whose reason names the category: off, on without a key, timeout, transport error, error status, rate limit, error body with a success status, unparsable output, schema violation, no valid requirement left
- [x] The timeout case returns within the configured limit, and a test proves it
- [x] The web part never receives an LLM error; the chain handles it once
- [x] Each category has a table-driven test that forces it
