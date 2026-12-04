# 01: Service starts and lists demo users

**What to build:** One command starts the service. On start it loads and validates the skill graph, creates the three demo users in the data file when none exists, and serves a Users page listing them. This is the first slice through every part: skill graph, store, web and tests.

**Blocked by:** None (can start immediately)

**Status:** resolved

Spec: `../spec.md`

- [x] The README's run command starts the service with no API key and no other setup
- [x] The Users page lists "New user", "PHP developer" and "Junior frontend developer"; no personal names appear
- [x] A skill graph with a duplicate ID, a missing parent or a cycle stops the start with a message naming the entry
- [x] The data file is created on first start and reused on the next; a write never leaves a half-written file
- [x] An interrupt shuts the service down cleanly
- [x] An unknown page returns 404
- [x] Web-level tests cover the Users page and a restart on the same data file; loading tests cover the invalid graphs
- [x] Work log entries D2 (server-rendered UI) and D4 (JSON file storage) are added in this ticket's commits, which carry the trailers
