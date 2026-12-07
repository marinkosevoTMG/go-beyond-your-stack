# 10: Demo controls and the stand-in endpoint

**What to build:** A marked demo controls strip on every page switches the LLM between on, off and three failure kinds while the service runs. A failure kind runs the real LLM client against a built-in endpoint that misbehaves.

**Blocked by:** 09

**Status:** resolved

Spec: `../spec.md`

- [x] The strip shows the mode in effect and switches between off, on, error status, timeout and garbage answer without a restart
- [x] The mode starts from the environment and a change is lost on restart
- [x] In a failure kind the real client runs unchanged against the built-in endpoint; no key is needed and nothing leaves the machine
- [x] Each failure kind ends the same way as the matching real failure in ticket 09
- [x] A mode change takes effect on the next goal submission
- [x] The strip says it is a demo control
- [x] Work log entry D7 (failure made visible) is added in this ticket's commits
