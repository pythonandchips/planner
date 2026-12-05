# Decisions — 202612042259-decision-records

## In force

| Decision | Choice | Set in |
| --- | --- | --- |
| Where decisions live | A separate `DECISIONS.md` in each plan folder, as the brief's acceptance criteria say | PLAN-001 |
| DECISIONS.md format | Two tables: `## In force` (Decision \| Choice \| Set in) and `## Replaced` (Decision \| Old choice \| Set in \| Replaced by) | PLAN-001 |
| Which section agents read | Only `## In force`. The prompts tell the agent that `## Replaced` is for the user and must not inform its work | PLAN-001 |
| Who writes DECISIONS.md | Only `planner plan`, at the end of its session, after it updates the table of contents. Explore, review, run and summarise never write it | PLAN-001 |
| Backfill replacements | When backfilling, the agent proposes which earlier rows a later plan replaced and asks the user to confirm, together with its other questions | PLAN-001 |
| Replacing a decision in force | The plan agent names each in-force decision the new plan would replace and asks the user to confirm. A confirmed one is recorded as a `Replaces: <decision>` row in the plan's Decisions table and moved to `## Replaced` | PLAN-001 |
| Which prompts read it | `plan`, base `explore` and the plan `review` only. `explore --deep` and the findings review are unchanged | PLAN-001 |
| Precedence in plan and explore | When DECISIONS.md exists, its `## In force` section is the list of decisions that stand. Earlier plans and findings are read for context, not to work out which decisions stand | PLAN-001 |
| Review use | The plan review reads `## In force` and reports, as a high-confidence finding, any part of the plan that goes against a decision in force without a `Replaces:` row for it | PLAN-001 |
| Review drift check and `--lens` | The drift check always runs, even with a lens | PLAN-001 |
| Table of contents | No change to its rules. DECISIONS.md appears in the `Other` group | PLAN-001 |
| Code shape | Mirror the table of contents: `plan.DecisionsFile` / `plan.DecisionsPath(folder)`, a `_decisions.md.tmpl` partial rendered by `prompt.Decisions(folder, update)`, and `DecisionsFile` / `Decisions` fields on `PlanData`, `ExploreData` and `ReviewData` | PLAN-001 |
| Untrusted content | Name the decisions file in the untrusted list of plan, base explore and the plan review | PLAN-001 |
| Docs | Update `README.md` (plan, explore, review sections) and `docs/GLOSSARY.md` (new entry, and mention it in the table of contents entry where relevant). Remove this item from "Advised TODO" in `docs/TODO.md` | PLAN-001 |
| Rule wording | The brief's wording, verbatim: "Add a decision only if it constrains work beyond this plan and isn't recorded in code, docs or issues. Remove it once it is." | PLAN-002 |
| Where the rule applies | Only to which rows go into DECISIONS.md. The plan's own Decisions table still records every question and answer | PLAN-002 |
| Rows copied from a plan | Only rows that pass the rule, after the user confirms which rows it leaves out. Rows that apply only to one plan (`Commit`, `Manual check: …`, `Allowed: …`, `PR comment: …`, `Replaces: …`) are always left out | PLAN-002 |
| Own plan's rows | The plan agent proposes which of its plan's rows the rule leaves out and asks the user with its other step 2 questions. Rows the user does not confirm are added | PLAN-002 |
| DECISIONS.md missing | `planner plan` creates it. If the folder has other `PLAN-*.md` files, it first builds the tables from their Decisions tables, keeping only rows that pass the rule, after the user confirms which rows it leaves out | PLAN-002 |
| Removing rows in force | The plan agent proposes the `## In force` rows now recorded in code, docs or issues, asks the user with its other step 2 questions, and deletes only the confirmed rows. They do not move to `## Replaced` | PLAN-002 |
| What "issues" means | No lookups outside the repository: the agent judges from the repository's files and the brief. "issues" stays in the rule text | PLAN-002 |
| Tests | Extend `TestDecisions` in `internal/prompt/prompt_test.go` only | PLAN-002 |
| Docs | No doc changes | PLAN-002 |

## Replaced

| Decision | Old choice | Set in | Replaced by |
| --- | --- | --- | --- |
| Rows copied from a plan | Every Decisions row except the ones that apply only to that plan: `Commit`, `Manual check: …`, `Allowed: …`, `PR comment: …` and `Replaces: …` | PLAN-001 | PLAN-002 |
| DECISIONS.md missing | `planner plan` creates it. If the folder has other `PLAN-*.md` files, it first builds the tables from all of their Decisions tables | PLAN-001 | PLAN-002 |
