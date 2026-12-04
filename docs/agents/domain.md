# Domain Docs

How the engineering skills should consume this repo's domain documentation when exploring the codebase.

## Before exploring, read these

- **`CHALLENGE.md`**: the brief and the scoring.
- **`.worklog/README.md`**: the decisions that shaped the solution. This repo keeps decisions there, with IDs (`D1`, `D2`, ...) and commit trailers, and has no `docs/adr/` folder. Do not create ADRs.
- **`GLOSSARY.md`** at the repo root, if it exists. If it doesn't, proceed silently; it is created when terms actually get resolved.

## Layout

Single-context: one `GLOSSARY.md` at the repo root.

## Use the glossary's vocabulary

When your output names a domain concept (in an issue title, a test name, a package or type name), use the term as defined in `GLOSSARY.md`. Don't drift to synonyms the glossary explicitly avoids.

If the concept you need isn't in the glossary yet, either you're inventing language the project doesn't use (reconsider) or there's a real gap (note it).

## Flag conflicts with logged decisions

If your output contradicts a decision in the work log, say so explicitly rather than silently overriding it, and ask the developer before changing course.
