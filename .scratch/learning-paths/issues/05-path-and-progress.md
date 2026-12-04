# 05: Path and progress

**What to build:** The Path page shows the goal's requirements as ordered steps, each with a reason and a status. A developer marks a step done, sees what comes next and how far along they are.

**Blocked by:** 03

**Status:** resolved

Spec: `../spec.md`

- [x] Steps are ordered by depth in the skill graph, then name, then ID; the same input always gives the same order
- [x] Each step shows the skill, the held level, the target level and a reason; a parent is described with "builds on", never "requires"
- [x] Exactly one step is marked next; met requirements appear as done
- [x] Marking a step done raises that skill in the profile to the target level and keeps its years; no done flag is stored
- [x] Lowering the level on the Profile page reopens the step
- [x] The page shows steps done out of the total, says when all are done, and says that completion is self-assessed
- [x] Table-driven tests cover order, reasons and status; a test fails if a status value exists that the code does not handle
- [x] Work log entry D5 (path rules) is added in this ticket's commits
