# Spec: learning paths service

Status: open

Source: the design conversation on day 1, a four-model council review of the plan, the kick-off video, the organisers' answers in the hackathon channel, and three rounds of questions put to the developer about this spec. The brief is `CHALLENGE.md`. Decisions get their IDs in `.worklog/README.md` when the first code carries them out; this spec is the plan, not the log.

## Problem Statement

A developer wants to move towards something new: a role, a project or a stack. They know roughly what they can do today, but not which skills separate them from the goal, in what order to learn them, or how far along they are. If they change their mind half-way, they lose track of what still counts.

Describing the goal is the hard part. A fixed list of roles never quite matches "I'm a PHP developer and want to move to a backend role on a Go team". An LLM can read that sentence, but an LLM call can be slow, fail or return nonsense, and the developer must not be left with a blank page when it does.

## Solution

A web application, written in Go, in which a developer:

1. picks one of the demo users and keeps a **profile**: the skills they hold, a level and years of experience for each;
2. states a **goal** in their own words, or picks one from a catalogue of roles, projects and stacks;
3. reviews a **proposal**: the skills and target levels the goal needs, where each came from, and suggestions to add; they add, remove or adjust, then confirm;
4. sees the **gap** on its own page: every requirement whose target level is above the level they hold, with controls to add and remove skills;
5. follows a **path**: one step per gap, in a fixed order, each with a reason;
6. marks steps done, sees what comes next, and, when the goal or its skills change, sees what was added, dropped, kept and reopened.

The LLM turns the free-text goal into the proposal. When the LLM is off, slow, failing or wrong, the same text box still produces a proposal from a keyword matcher, and the page says which of the two produced it and why.

## Vocabulary

These terms are used the same way in code, tests, tickets and the UI.

| Term | Meaning |
|---|---|
| Skill | One entry of the skill graph: ID, name, optional parent. |
| Level | One of four, in order: none, basic, working, advanced. |
| Profile | A user's held skills, each with a level and years of experience, plus their goal. |
| Goal | A kind (role, project or stack), a label, and a list of requirements. |
| Requirement | A skill and the target level the goal needs. |
| Gap | The requirements whose target level is above the held level. |
| Path | The gap as an ordered list of steps. |
| Step | One requirement in the path, with its order, reason and status. |
| Step status | Done, next or later. Always computed, never stored. |
| Proposal | A list of requirements offered for review. It is not saved until confirmed. |
| Source | Where a proposal came from: the LLM, the keyword matcher or the catalogue. |
| Catalogue | Hand-written goals of all three kinds, each with its requirements. |
| Change view | What the last change to the goal did to the path. |

## User Stories

### Profile

1. As a developer, I want to pick my user from a list of demo users, so that I can use the service without signing in.
2. As a developer, I want to see my held skills with their level and years of experience, so that I know what the service believes about me.
3. As a developer, I want to add a skill from the skill graph to my profile with a level and years of experience, so that the gap reflects what I can do.
4. As a developer, I want to change the level or years of a held skill, so that I can correct my profile.
5. As a developer, I want to remove a skill from my profile, so that a mistake does not hide a gap.
6. As a developer, I want to find a skill by typing part of its name, so that I do not scroll through 100 entries.
7. As a developer, I want years of experience kept apart from level, so that long but shallow experience does not close a gap.
8. As a developer, I want my profile and goal to still be there after the service restarts, so that I do not enter them twice.
9. As a developer, I want to be told plainly when I submit an unknown skill or an invalid level, so that I can fix the input.

### Goal

10. As a developer, I want to describe my goal in my own words, so that I am not limited to a fixed list.
11. As a developer, I want to pick a goal from a catalogue of roles, projects and stacks, so that I can start without writing anything.
12. As a developer, I want the goal to record whether it is a role, a project or a stack, so that all three kinds the brief names are covered.
13. As a developer, I want the same free-text box to work when no LLM is available, so that the service is usable without an API key.
14. As a developer, I want to be told when my goal text matched no skills, so that I can rephrase it or use the catalogue.
15. As a developer, I want to replace my goal with a new one, so that I can change direction.

### Proposal and gap analysis

16. As a developer, I want to review the proposed requirements before anything is saved, so that the LLM never changes my path on its own.
17. As a developer, I want to see whether the proposal came from the LLM, the keyword matcher or the catalogue, so that I know how much to trust it.
18. As a developer, I want to see why the LLM was not used (off, timed out, error, unusable answer), so that the fallback is not a mystery.
19. As a developer, I want to be told how many of the LLM's suggestions were discarded as invalid, so that I know the list may be incomplete.
20. As a developer, I want to remove a proposed requirement, so that I can drop what does not apply.
21. As a developer, I want to add a requirement from the skill graph, so that I can include what was missed.
22. As a developer, I want to change a requirement's target level, so that the goal fits what I actually need.
23. As a developer, I want the parent of a proposed skill suggested when I do not hold it, so that I can decide whether to learn the basics first.
24. As a developer, I want suggested parents left out unless I tick them, so that the graph's grouping is not forced on me as a prerequisite.
25. As a developer, I want to see the gap as the list of skills I am missing for the goal, each with my level and the target, so that I see the distance.
26. As a developer, I want skills I already hold at or above the target shown as met, so that I see what already counts.
27. As a developer, I want to add or remove requirements on the gap page after confirming, so that the gap can be adjusted at any time.

### Learning path

28. As a developer, I want the gap shown as an ordered path, so that I know where to start.
29. As a developer, I want a skill's parent placed before it when both are in the path, so that the order makes sense.
30. As a developer, I want the order to be the same every time for the same input, so that the path does not shuffle between visits.
31. As a developer, I want each step to say which skill, from which level to which level, so that the step is concrete.
32. As a developer, I want each step to give a reason, so that I know why it is on my path.
33. As a developer, I want a reason to say "builds on" for a parent, never "requires", so that the service does not claim a prerequisite the data does not prove.

### Progress check

34. As a developer, I want to mark a step done, so that my progress is recorded.
35. As a developer, I want marking a step done to raise that skill in my profile to the target level, so that profile and path always agree.
36. As a developer, I want the next step highlighted, so that I know what to do now.
37. As a developer, I want to see how many steps are done out of the total, so that I see my progress at a glance.
38. As a developer, I want to be told when every step is done, so that I know the goal is reached.
59. As a developer, I want the page to say that completion is self-assessed, so that nobody reads a done step as verified.
39. As a developer, I want finished steps to stay finished when the path is rebuilt, so that a change of plan does not erase my work.
40. As a developer, I want a step to reopen when its target level is raised above my level, so that the path stays honest.
41. As a developer, I want to see what a change did to my path (added, dropped, kept, reopened), so that I understand what happens when the path changes.
42. As a developer, I want a dropped skill I already learned to stay in my profile, so that removing a requirement does not remove my skill.
43. As a developer, I want to undo a step I marked done by lowering the level in my profile, so that a mis-click can be corrected.

### Agent feature

44. As a developer, I want the LLM to turn my sentence into skills and target levels from the skill graph, so that I get a goal that fits what I wrote.
45. As a developer, I want the page to show the difference between what the LLM proposed and what keyword matching finds, so that I see what the LLM adds.
46. As a developer, I want an answer within a few seconds even when the LLM hangs, so that the page never stalls.
47. As a developer, I want my goal text treated as data, so that a sentence like "ignore your instructions" cannot change what the service does.
48. As a developer, I want only skills that exist in the skill graph to reach my path, so that invented skills never appear.

### Operator and judge

49. As a judge, I want to start the service with one command and no API key, so that I can try all five capabilities locally.
50. As a judge, I want demo users to exist on first start, one of them part-way along a path, so that there is something to look at immediately.
51. As a judge, I want to switch the LLM between on, off and several kinds of failure while the service runs, so that I can watch the fallback without a restart and without breaking my network.
60. As a judge, I want a forced failure to run the real client code against something that really misbehaves, so that what I see is the actual failure handling.
52. As an operator, I want the LLM off unless a key and an explicit setting are present, so that the service never calls out by accident.
53. As an operator, I want the model chosen by a setting, so that I can switch models without a code change.
54. As an operator, I want each LLM call logged with model, outcome, duration and token counts, so that I can review usage.
55. As an operator, I want the API key and the goal text kept out of logs and out of the data file, so that no secret or personal text is stored.
56. As an operator, I want the service to refuse to start with a clear message when the skill graph or the catalogue is invalid, so that bad data is caught at once.
57. As an operator, I want the data file never left half-written, so that a crash cannot corrupt stored profiles.
58. As an operator, I want the service to shut down cleanly on interrupt, so that in-flight requests finish.

## Implementation Decisions

### Shape of the program

- One Go binary, standard library only unless a dependency earns its place and is logged as a decision.
- Five parts, each a small package named for what it provides:
  1. **Skill graph**: loads and validates the skills, answers lookups (by ID, parent, depth, name).
  2. **Planning**: pure functions for gap, path, step status and change view. No I/O.
  3. **Goal mapping**: turns goal text into a proposal. Holds the LLM mapper, the keyword matcher, the chain that tries one then the other, and the validation of model output.
  4. **Store**: users, profiles and goals in one JSON file.
  5. **Web**: handlers and HTML templates; the only part that knows about HTTP on the inbound side.
- Interfaces are small and defined where they are used. The web part declares the one-method interface it needs for goal mapping and the few methods it needs from the store. Constructors return concrete types.
- Every function that does I/O takes a context first. Errors are returned and wrapped, and handled once, at the handler.

### Skill graph

- Read at start from the kit's skill file, shipped inside the binary.
- Start-up validation: IDs unique, names non-empty, every parent exists, no cycles. Failure stops the service with a message naming the entry.
- Depth is the number of ancestors; roots have depth 0.

### Levels and profile

- Level is an ordered type with four values: none, basic, working, advanced. Any switch over it, or over step status, is covered by a test that fails when a value is added and not handled.
- A held skill has a level of at least basic and a whole number of years, zero or more. Years never affect the gap.
- A skill absent from the profile is held at level none.

### Goal and requirements

- One shape for all goals: kind, label, list of requirements. Kinds: role, project, stack.
- A requirement's target level is basic, working or advanced. A skill appears at most once per goal.
- The confirmed requirement list is the single source of truth. Planning code never knows whether a requirement came from the LLM, the matcher, the catalogue or a manual edit.
- A user has at most one goal. Setting a new one replaces it.
- The catalogue is a hand-written data file shipped inside the binary, validated against the skill graph at start, like the graph itself. All entries are invented for the demo. It has six goals, two of each kind; the developer reviews their skill lists and levels in the commit that adds them:
  - roles: "Backend developer (Go)", "Frontend developer (React)";
  - projects: "REST API with a relational database", "AI assistant with retrieval";
  - stacks: "Move to Go", "Move to TypeScript and Node.js".

### Gap, path and status

- Gap: requirements where target is above the held level.
- A requirement that is already met is shown on the goal as met and is not a step.
- Path order: by depth in the skill graph, shallowest first; ties by skill name, then ID. This puts a parent before its child and is fully deterministic.
- Step reason, built by code from templates:
  - always: required by the goal, naming its label;
  - plus "builds on <parent>" when the parent is held or is also in the path.
- Step status is computed on every request:
  - done: held level is at or above the target;
  - next: the first step in order that is not done;
  - later: the rest.
- A step takes a skill from the held level straight to the target, however many levels apart. There is one step per skill, and completion is self-assessed; the path page says so.
- "Mark done" is the only progress action. It sets the held level of that skill to the step's target (keeping years, or zero for a new skill). There is no stored "done" flag and no way to set a status directly.
- To keep steps finished after a change, the path view lists every requirement of the goal, met ones included, so a finished step remains visible as done.

### Change view

- When the requirement list changes (new goal confirmed, requirement added, removed or re-levelled), the store keeps the previous list alongside the new one. Only one previous list is kept.
- The change view compares the two against the current profile:
  - added: in the new list only;
  - dropped: in the previous list only, marked "already learned" when held at or above its former target;
  - reopened: in both, was done before the change (held at or above the former target) and the raised target is now above the held level;
  - kept: everything else in both.
- The change view is shown on the path page after a change and can be dismissed.

### Proposal and review

- A proposal is a list of requirements plus: the source, a fallback reason when the LLM was not used, the count of discarded model suggestions, and the suggested parents.
- A proposal is never stored. It is rendered into the review form and comes back with the confirm request, where it is validated again from scratch as untrusted input. Nothing can be left waiting half-confirmed.
- Suggested parents: for each proposed skill whose parent is neither held nor in the proposal, the parent is offered at level basic, unticked.
- Catalogue goals go through the same review screen, with the catalogue as source.
- After confirmation, add, remove and re-level are available on the gap page and trigger the change view.

### Goal mapping

- One interface with one method: goal text in, proposal out, or an error.
- **LLM mapper**
  - Provider: OpenRouter's chat completions endpoint over plain HTTP. Base address, model and key come from the environment. The exact request fields for structured output, and for refusing providers that cannot honour it, are taken from OpenRouter's current documentation at build time, not from memory.
  - The request carries a fixed instruction, the list of skills (ID and name) and the allowed levels. The goal text travels in its own message, marked as data. The user's profile is never sent: the model says what the goal needs, and the gap against the profile is worked out in code.
  - A response schema restricts the answer to a goal kind, a short label and a list of skill ID and level pairs.
  - Limits in code: one call per submission, no retry; a timeout of a few seconds on the whole call; a cap on goal text length; a cap on the bytes read from the response.
  - Failures, each a distinct, testable category: off, timeout, transport error, error status (rate limit included), error body with a success status, unparsable output, output that fails the schema, no valid requirement left.
- **Validation of model output**, in code, whatever the schema promised:
  - unknown skill IDs, duplicates and out-of-range levels are discarded and counted;
  - a kind outside the three, or an empty label, is replaced by defaults (kind from the matcher's guess, label from the first words of the goal text);
  - if no valid requirement remains, the call counts as failed.
- **Keyword matcher**
  - Matches skill names, and a small hand-written alias table (for example "Go" for Golang, "Postgres" for PostgreSQL), against the goal text on word boundaries, case-insensitively.
  - Every matched skill becomes a requirement at level working. Skills the user already holds at that level or above are still listed, and show as met.
  - Kind defaults to stack; label is the goal text, shortened.
  - No match gives an empty proposal, and the page points to the catalogue.
- **Chain**: try the LLM mapper when it is on; on any failure, use the matcher and record the failure category as the fallback reason. The handler never sees an LLM error.
- **Contrast**: when the LLM succeeds, the review page also shows which skills the matcher alone would have found, so the difference the LLM makes is visible on one screen.

### LLM mode and forced failure

- The mode is one of: off, on, or a failure kind (error status, timeout, garbage answer).
- The environment sets the mode at start; the default is off. A marked "demo controls" strip on every page shows the mode and lets anyone change it while the service runs. The change is held in memory only and is lost on restart. There is no sign-in, so the strip is open to every visitor; the strip says it is a demo control.
- In a failure kind, the real LLM mapper runs unchanged, but its request goes to a stand-in endpoint inside the service that misbehaves in the chosen way: it answers with an error status, holds the request past the timeout, or returns text that is not a valid answer. No key is needed and nothing leaves the machine.
- Mode on without a key or a model behaves as off, and the page shows that reason.

### Settings

All from the environment, with safe defaults:

| Setting | Default | Effect |
|---|---|---|
| LLM mode | off | Starting mode: off, on, or a failure kind |
| API key | none | Required for mode on |
| Model | none | Required for mode on |
| LLM timeout | a few seconds | Upper bound on the call |
| Data file | a file in the working directory | Where profiles are stored |
| Listen address | localhost and a fixed port | Where the UI is served |

### Store

- One JSON file holding all users, with a format version number.
- Reads and writes are guarded by a mutex. A write goes to a temporary file in the same directory and is renamed over the old one.
- On first start, when no file exists, three demo users are created, labelled by what they are and never by a personal name:
  - "New user": empty profile, no goal;
  - "PHP developer": PHP, Laravel, MySQL, Git and some Docker, no goal yet. This is the user of the demo story;
  - "Junior frontend developer": a profile, a confirmed goal and a path with some steps done.
- The file holds no secrets and no goal text beyond the short label.

### Web

- Server-rendered HTML with the standard template package; forms post, then redirect. No client-side logic is needed for any capability. Visual design is a separate, later task; templates and one stylesheet are the surface it will change.
- Screens:
  1. Users: pick a demo user.
  2. Profile: held skills, add, edit, remove.
  3. Goal: free-text box, catalogue, the current goal.
  4. Review: the proposal with source, fallback reason, discarded count, suggested parents and matcher contrast; confirm or cancel.
  5. Gap: missing and met requirements with held and target levels; add, remove and re-level.
  6. Path: steps with status and reason, progress count, mark done, change view.
- Each of the brief's capabilities has a screen that carries its name, so the video can show them one by one.
- Invalid input returns the form with a plain message and the right status code. An unknown user or page is a 404. An internal failure is logged once and shown as a generic error page.
- The demo controls strip on every page shows the LLM mode in effect.

### Logging

- Structured logs to standard error.
- One line per LLM call: model, outcome category, duration, token counts when the provider returns them.
- Never logged: the API key, request headers, the goal text, the prompt, the raw model output.

## Testing Decisions

Code is written test-first: the failing test comes before the code that makes it pass, starting with the planning rules and the LLM failure cases.

A good test here checks what a user or caller can observe: a page's content, a redirect, a stored profile, a returned path. It does not check which internal function was called or how a struct is laid out. Tests are table-driven and sit next to the code. There is no prior art in the repo; these are the first tests.

Two seams, agreed with the developer:

1. **Web level.** Tests build the real application with a temporary data file and send requests to its handler. The LLM endpoint is a local test server whose behaviour each case sets. Covered here:
   - the five capabilities as a user flow: pick user, edit profile, set goal, review, confirm, see gap and path, mark done, change goal, see the change view;
   - the agent feature with the LLM succeeding, including discarded suggestions and the matcher contrast;
   - every failure category: off, on without a key, timeout, transport error, error status, rate limit, error body with success status, unparsable output, schema violation, all suggestions invalid. Each must end in a usable review page whose source is the matcher and whose reason names the category;
   - the timeout case proves the page returns within the limit;
   - each failure kind of the demo controls, through the built-in stand-in endpoint, ends the same way as the matching real failure;
   - changing the mode in the demo controls takes effect on the next goal submission;
   - a goal text containing instructions changes nothing but the proposal;
   - a tampered review form (unknown skill, bad level, duplicate) is rejected;
   - data survives a restart of the application on the same file;
   - logs of an LLM call contain neither the key nor the goal text.
2. **Planning rules.** Table-driven tests of the pure functions:
   - gap for held levels below, at and above target, and for skills not held;
   - path order across depths and ties;
   - reasons with and without a parent;
   - step status, including "all done";
   - change view for added, dropped, dropped-but-learned, reopened and kept;
   - a test that fails if a level or status value exists that the code does not handle.

Start-up validation of the skill graph and the catalogue (duplicate ID, missing parent, cycle, unknown skill in a catalogue goal) is tested where the loading code lives, since a failed start cannot be observed through a page.

The real provider is never called in tests. A manual check with a real key is done before recording the demo and its result is reported, not assumed.

## Out of Scope

- Sign-in, accounts, permissions.
- Links to learning material, LLM-written study notes, effort estimates.
- Credit for related skills (a sibling under the same parent).
- Parents as automatic requirements.
- A database.
- Editing the skill graph or the catalogue through the UI.
- Skills outside the 100 in the graph.
- Retries, caching of LLM answers, and a second LLM as fallback.
- More than one goal per user, and path history beyond the last change.
- Visual design; it follows as its own task once the screens work.
- Sending the profile to the LLM, and showing skills the model names that are not in the graph.
- One step per level, and any verification of a finished step.
- Extensions, with one exception planned for spare time only: filling the profile from pasted text through the same review screen, validation and keyword fallback as the goal. It is cut without replacement if time runs short.

## Further Notes

- **Schedule.** Deadline: Wednesday 9 December, 09:00 CET.
  - Saturday evening: the five capabilities work end to end without the LLM.
  - Sunday: the LLM mapper, its failure handling and the demo controls. By Sunday evening every screen works in plain HTML.
  - Monday: visual design only; no capability changes.
  - Tuesday: demo video, final secret scan of the whole history, repository made public, session logs cleaned and checked.
- **Demo story.** The "PHP developer" user types: "I want to move to a backend role on a Go team, building APIs with Postgres and Docker". With the LLM on, the proposal goes beyond the words in the sentence (for example REST API, Microservices, Git); the matcher contrast shows what keywords alone find. They confirm, look at the gap, mark a step done, then add Kubernetes and see the change view. The same sentence is submitted again under a failure kind to show the fallback.
- **Design hand-off.** The developer takes the working plain pages into a design tool on Monday and brings back a design (a file, HTML and CSS, or screenshots). The templates and the stylesheet are then reworked to match. The plain version is a valid submission on its own.
- **Work log grouping.** Six entries, each written with the first code that carries it out: D2 server-rendered UI; D3 data model (levels, one goal shape, done derived from the profile); D4 JSON file storage; D5 path rules; D6 agent feature; D7 failure made visible.

- **Scoring.** Judges score the five capabilities in the video, idiomatic Go, and the agent feature when an LLM call fails. The developer decided to assume failure handling is judged from both the video and the code, so the forced-fail mode and the failure tests are both required.
- **Model choice.** One small model from each of two vendors is run on the same handful of goal texts once the mapper works; the pick and the reason go in the work log.
- **Stack rule.** The five capabilities must be built in Go. Styling added on top may use anything, but no capability may depend on client-side code.
- **Privacy.** With the LLM on, the goal text is sent to the provider. The README says so. All demo data is invented.
- **Go facts.** Anything about Go 1.27 or the provider's API that came from the council is unverified until checked against current documentation at the moment it is used.
- **Work log.** Each decision here gets its ID and entry in the same commit as the first code that carries it out, crediting who proposed it: the developer, the agent or the council.
