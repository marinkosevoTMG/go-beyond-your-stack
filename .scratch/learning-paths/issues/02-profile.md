# 02: Profile

**What to build:** A developer picks a user and sees their held skills with level and years of experience. They can add a skill from the skill graph, change its level or years, and remove it.

**Blocked by:** 01

**Status:** resolved

Spec: `../spec.md`

- [x] The Profile page shows each held skill with its level (basic, working, advanced) and years
- [x] A skill can be found by typing part of its name
- [x] Adding, editing and removing a held skill is saved and survives a restart
- [x] An unknown skill, an invalid level or negative years is rejected with a plain message and the form is shown again
- [x] An unknown user returns 404
- [x] A test fails if a level value exists that the code does not handle
- [x] Work log entry D3 (data model) is added in this ticket's commits
