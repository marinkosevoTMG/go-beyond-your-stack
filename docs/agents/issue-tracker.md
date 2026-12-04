# Issue tracker: Local Markdown

Issues and specs for this repo live as markdown files in `.scratch/`. They are committed with the code.

## Conventions

- One feature per directory: `.scratch/<feature-slug>/`
- The spec is `.scratch/<feature-slug>/spec.md`
- Implementation issues are one file per ticket at `.scratch/<feature-slug>/issues/<NN>-<slug>.md`, numbered from `01`, never a single combined tickets file
- A `**Status:**` line near the top of each issue file records its state (`open`, `claimed`, `resolved`)
- A `**Blocked by:**` line near the top lists the tickets that must be resolved first
- Comments and conversation history append to the bottom of the file under a `## Comments` heading
- No personal details (names, emails, paths, account IDs) in any of these files

## When a skill says "publish to the issue tracker"

Create a new file under `.scratch/<feature-slug>/` (creating the directory if needed).

## When a skill says "fetch the relevant ticket"

Read the file at the referenced path. The user will normally pass the path or the issue number directly.
