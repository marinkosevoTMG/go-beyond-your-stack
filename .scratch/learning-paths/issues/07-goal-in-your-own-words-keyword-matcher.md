# 07: Goal in your own words, keyword matcher

**What to build:** A developer types a goal as free text. With no LLM involved, a keyword matcher finds skill names and aliases in the text and produces a proposal for review.

**Blocked by:** 03

**Status:** open

Spec: `../spec.md`

- [ ] The Goal page has a free-text box with a length limit; over-long text is rejected with a plain message
- [ ] Skill names and aliases are matched on word boundaries, case-insensitively ("Go" finds Golang, "Postgres" finds PostgreSQL, "going" finds nothing)
- [ ] Each match becomes a requirement at level working; the Review page shows "keyword matcher" as the source
- [ ] For a proposed skill whose parent is neither held nor proposed, the parent is offered at level basic, unticked
- [ ] Text that matches nothing shows a message pointing to the catalogue
- [ ] The web part reaches goal mapping through a one-method interface it declares itself
- [ ] Tests cover matching, aliases, the no-match case and suggested parents
