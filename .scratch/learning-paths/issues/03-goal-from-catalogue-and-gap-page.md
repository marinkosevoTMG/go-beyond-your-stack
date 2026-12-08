# 03: Goal from the catalogue, and the Gap page

**What to build:** A developer picks one of the six catalogue goals, reviews its requirements, confirms, and sees the Gap page: the skills missing for the goal and the ones already met.

**Blocked by:** 02

**Status:** resolved

Spec: `../spec.md`

- [x] The Goal page lists six catalogue goals, two each of role, project and stack
- [x] A catalogue goal that names an unknown skill or an invalid level stops the start with a clear message
- [x] Picking a goal opens the Review page with its requirements and "catalogue" as the source; nothing is saved until confirm
- [x] On the Review page a requirement can be removed or re-levelled before confirming
- [x] A tampered review form (unknown skill, bad level, duplicate skill) is rejected
- [x] After confirming, the Gap page shows each requirement with held level and target level, split into missing and met
- [x] Confirming a new goal replaces the old one
- [x] Table-driven tests cover the gap for held levels below, at and above target and for skills not held
- [x] The developer has reviewed the catalogue's skill lists and levels
