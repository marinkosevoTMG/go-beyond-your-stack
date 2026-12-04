# 07: Goal in your own words, keyword matcher

**What to build:** A developer types a goal as free text. With no LLM involved, a keyword matcher finds skill names and aliases in the text and produces a proposal for review.

**Blocked by:** 03

**Status:** resolved

Spec: `../spec.md`

- [x] The Goal page has a free-text box with a length limit; over-long text is rejected with a plain message
- [x] Skill names and aliases are matched on word boundaries, case-insensitively ("Go" finds Golang, "Postgres" finds PostgreSQL, "going" finds nothing)
- [x] Each match becomes a requirement at level working; the Review page shows "keyword matcher" as the source
- [x] For a proposed skill whose parent is neither held nor proposed, the parent is offered at level basic, unticked
- [x] Text that matches nothing shows a message pointing to the catalogue
- [x] The web part reaches goal mapping through a one-method interface it declares itself
- [x] Tests cover matching, aliases, the no-match case and suggested parents
