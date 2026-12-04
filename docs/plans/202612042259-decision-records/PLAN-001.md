# PLAN-001 — Keep a DECISIONS.md in each plan folder

Add a `DECISIONS.md` file to each plan folder. It lists the decisions in force and, in a separate table, the
decisions a later plan replaced and which plan replaced each one. `planner plan` creates or updates it at the end
of its session, after the table of contents. When it creates the file in a folder that already has plans, it
first builds the file from their Decisions tables. `planner plan`, `planner explore` (not `--deep`) and
`planner review` of a plan (not of findings) read its `## In force` section before they start. Plan and explore
treat that section as the decisions that stand. The plan review reports any part of the plan that goes against a
decision in force, with or without a lens. The change touches the plan, explore and review prompts and their CLI
wiring, adds a shared template partial and a path helper, and updates `README.md`, `docs/GLOSSARY.md` and
`docs/TODO.md`.

## Decisions (resolved, do not revisit)

| Decision | Choice |
| --- | --- |
| Where decisions live | A separate `DECISIONS.md` in each plan folder, as the brief's acceptance criteria say |
| DECISIONS.md format | Two tables: `## In force` (Decision \| Choice \| Set in) and `## Replaced` (Decision \| Old choice \| Set in \| Replaced by) |
| Which section agents read | Only `## In force`. The prompts tell the agent that `## Replaced` is for the user and must not inform its work |
| Rows copied from a plan | Every Decisions row except the ones that apply only to that plan: `Commit`, `Manual check: …`, `Allowed: …`, `PR comment: …` and `Replaces: …` |
| Who writes DECISIONS.md | Only `planner plan`, at the end of its session, after it updates the table of contents. Explore, review, run and summarise never write it |
| DECISIONS.md missing | `planner plan` creates it. If the folder has other `PLAN-*.md` files, it first builds the tables from all of their Decisions tables |
| Backfill replacements | When backfilling, the agent proposes which earlier rows a later plan replaced and asks the user to confirm, together with its other questions |
| Replacing a decision in force | The plan agent names each in-force decision the new plan would replace and asks the user to confirm. A confirmed one is recorded as a `Replaces: <decision>` row in the plan's Decisions table and moved to `## Replaced` |
| Which prompts read it | `plan`, base `explore` and the plan `review` only. `explore --deep` and the findings review are unchanged |
| Precedence in plan and explore | When DECISIONS.md exists, its `## In force` section is the list of decisions that stand. Earlier plans and findings are read for context, not to work out which decisions stand |
| Review use | The plan review reads `## In force` and reports, as a high-confidence finding, any part of the plan that goes against a decision in force without a `Replaces:` row for it |
| Review drift check and `--lens` | The drift check always runs, even with a lens |
| Table of contents | No change to its rules. DECISIONS.md appears in the `Other` group |
| Code shape | Mirror the table of contents: `plan.DecisionsFile` / `plan.DecisionsPath(folder)`, a `_decisions.md.tmpl` partial rendered by `prompt.Decisions(folder, update)`, and `DecisionsFile` / `Decisions` fields on `PlanData`, `ExploreData` and `ReviewData` |
| Untrusted content | Name the decisions file in the untrusted list of plan, base explore and the plan review |
| Docs | Update `README.md` (plan, explore, review sections) and `docs/GLOSSARY.md` (new entry, and mention it in the table of contents entry where relevant). Remove this item from "Advised TODO" in `docs/TODO.md` |
| Commit | Yes |

## Files to create / change

Create:

- `internal/plan/decisions.go`: `DecisionsFile` constant and `DecisionsPath` function.
- `internal/plan/decisions_test.go`
- `internal/prompt/templates/_decisions.md.tmpl`

Change:

- `internal/prompt/prompt.go`: new `Decisions` function, and new fields on `PlanData`, `ExploreData`,
  `ReviewData`.
- `internal/prompt/prompt_test.go`
- `internal/prompt/templates/plan.md.tmpl`
- `internal/prompt/templates/explore.md.tmpl`
- `internal/prompt/templates/review.md.tmpl`
- `internal/cli/plan.go`, `internal/cli/explore.go`, `internal/cli/review.go`
- `internal/cli/plan_test.go`, `internal/cli/explore_test.go`, `internal/cli/review_test.go`
- `README.md`, `docs/GLOSSARY.md`, `docs/TODO.md`

Do not change `explore_deep.md.tmpl`, `review_findings.md.tmpl`, `run.md.tmpl`, `summarise.md.tmpl`,
`toc.md.tmpl`, `_table_of_content.md.tmpl` or `internal/agent/claude.go`. The plan agent runs without a tool
restriction, so it can write DECISIONS.md already. Explore and review only read the file, which their `Read`
tool allows.

## Implementation

### 1. Path helper — `internal/plan/decisions.go`

Follow `internal/plan/toc.go`:

```go
package plan

// DecisionsFile lists the decisions in force in a plan folder and the ones a later plan replaced.
const DecisionsFile = "DECISIONS.md"

// DecisionsPath is the decisions file in folder.
func DecisionsPath(folder string) string { return Join(folder, DecisionsFile) }
```

`decisions_test.go` follows `toc_test.go`: `TestDecisionsPath` / "puts the file in the folder" checks
`"docs/plans/x/DECISIONS.md" == DecisionsPath("docs/plans/x")`.

### 2. Partial — `internal/prompt/templates/_decisions.md.tmpl`

It is rendered with `Folder`, `DecisionsFile`, `Name` (the folder's base name) and `Update`. Use this text, keeping
line breaks in the same style as `_table_of_content.md.tmpl`:

````
`{{.DecisionsFile}}` lists the decisions in force in
`{{.Folder}}/` and the decisions a later plan
replaced, in exactly this format:

```markdown
# Decisions — {{.Name}}

## In force

| Decision | Choice | Set in |
| --- | --- | --- |
| <decision> | <choice> | PLAN-<NNN> |

## Replaced

| Decision | Old choice | Set in | Replaced by |
| --- | --- | --- | --- |
| <decision> | <old choice> | PLAN-<NNN> | PLAN-<NNN> |
```

Only the `## In force` section says which decisions
stand. Read only that section. The `## Replaced`
section is for the user: do not let it inform your
work.
{{if .Update}}
Update `{{.DecisionsFile}}` when this prompt says to:

- If it does not exist, create it. When the folder
  has `PLAN-*.md` files other than the one you
  wrote, first build both tables from their
  Decisions tables, in plan number order. Propose
  which earlier rows a later plan replaced, and ask
  the user to confirm with your other questions in
  step 2. Put only the rows they confirm under
  `## Replaced`.
- Add each row of your plan's Decisions table under
  `## In force`, with your plan in `Set in`. Leave
  out the rows that apply only to one plan:
  `Commit`, `Manual check: …`, `Allowed: …`,
  `PR comment: …` and `Replaces: …`.
- For each `Replaces: <decision>` row in your plan,
  move that decision's row from `## In force` to
  `## Replaced`, with its choice as `Old choice` and
  your plan in `Replaced by`.
- Leave every other row as it is. Write "None." under
  a section with no rows instead of the table.
{{end}}
````

Render it with a trailing-newline trim, the same way `Untrusted` does, so it slots into the templates cleanly.

### 3. `internal/prompt/prompt.go`

- Add `DecisionsFile, Decisions string` to `PlanData`, `ExploreData` and `ReviewData`.
- Add:

```go
// Decisions renders the decisions file format for folder, followed by the update rules when update is true.
func Decisions(folder string, update bool) (string, error)
```

  It renders `_decisions.md.tmpl` with `{Folder, DecisionsFile, Name, Update}` =
  `{folder, plan.DecisionsPath(folder), plan.Base(folder), update}` and trims the trailing `"\n"`.

### 4. Plan prompt — `plan.md.tmpl` and `internal/cli/plan.go`

`plan.go`: set `DecisionsFile: plan.DecisionsPath(folder)` and `Decisions` from `prompt.Decisions(folder, true)`.
Change the untrusted source `"earlier plans and findings, and the table of contents"` to
`"earlier plans and findings, the decisions file, and the table of contents"`.

`plan.md.tmpl`:

- Rule 1: `You may write only `{{.PlanFile}}`, `{{.DecisionsFile}}` as described under "Decisions file", and
  `{{.TocFile}}` as described under "Table of contents".`
- Step 1: after `Read `{{.IterationFile}}`.`, add:
  `If `{{.DecisionsFile}}` exists, read its `## In force` section. It is the list of decisions that stand.
  Treat them as settled, not something to ask about again.`
  Replace the closing sentences `Earlier plans and findings record decisions that still apply. Treat them as
  established context, not something to ask about again.` with:
  `When `{{.DecisionsFile}}` exists, read earlier plans and findings for context only, not to work out which
  decisions stand. When it does not exist, earlier plans and findings record decisions that still apply. Treat
  them as established context, not something to ask about again.`
  Keep every other sentence of step 1 word for word.
- Step 2: before `Keep iterating`, add:
  `If an answer would change a decision in the `## In force` section of `{{.DecisionsFile}}`, name that decision
  and ask the user to confirm that this plan replaces it. Record each one the user confirms as a Decisions row
  `Replaces: <decision>` with the choice `Yes, confirmed by the user`.`
- New step 7 after step 6: `7. **Update the decisions file.** After updating the table of contents, create or
  update `{{.DecisionsFile}}` as described under "Decisions file".`
- New section `## Decisions file` with `{{.Decisions}}`, placed just before `## Table of contents`.

### 5. Explore prompt — `explore.md.tmpl` and `internal/cli/explore.go`

`explore.go`: set `DecisionsFile: plan.DecisionsPath(folder)` and `Decisions` from
`prompt.Decisions(folder, false)` for both the deep and base calls (the deep template ignores them). Only when
`deep` is false, use `"earlier plans and findings, the decisions file, and the table of contents"` as the second
untrusted source. The deep list stays as it is.

`explore.md.tmpl`:

- Rules stay as they are. Explore never writes the decisions file.
- Step 1: add the same two changes as the plan prompt's step 1, in the template's narrow line wrapping. Keep every
  other sentence word for word. The existing tests in `explore_test.go` match those sentences.
- New section `## Decisions file` with `{{.Decisions}}`, placed just before `## Table of contents`.

### 6. Review prompt — `review.md.tmpl` and `internal/cli/review.go`

`review.go`: set `DecisionsFile: plan.DecisionsPath(folder)` and `Decisions` from
`prompt.Decisions(folder, false)`. Only when `findings` is false, add `"the decisions file"` to the untrusted
sources, between `"repository files"` and `"the table of contents"`. The findings review is unchanged.

`review.md.tmpl`:

- Opening paragraph: change `Do not read other files in the plan folder, except to update the table of contents
  as described under "Table of contents". Never use them to inform the review.` to
  `Do not read other files in the plan folder, except `{{.DecisionsFile}}` as described under "Decisions in
  force", and except to update the table of contents as described under "Table of contents". Never use them to
  inform the review.` The last sentence stays word for word, because the existing test matches it.
- New section `## Decisions in force` after `## Focus` and before `## Report`:

  ```
  This check applies whether or not there is a lens.
  If `{{.DecisionsFile}}` exists, read its
  `## In force` section before you review the plan.
  Report as a high-confidence finding each place where
  the plan goes against a decision in force and its
  Decisions table has no `Replaces: <decision>` row
  for it. If `{{.DecisionsFile}}` does not exist,
  skip this check.

  {{.Decisions}}
  ```

### 7. Tests

Use the existing style: `t.Run` descriptions in the present tense, `assertIncludes` for several substrings,
`strings.Index` comparisons for order.

- `internal/prompt/prompt_test.go`, new `TestDecisions`:
  - "renders the format without update rules": `Decisions("docs/plans/x", false)` contains
    `# Decisions — x`, `## In force`, `| Decision | Choice | Set in |`, `## Replaced`,
    `| Decision | Old choice | Set in | Replaced by |`, `Read only that section.`, and
    `docs/plans/x/DECISIONS.md`. It does not contain `create it`, and has no trailing newline.
  - "renders the update rules after the format": with `true` it contains `create it`, `ask the user to confirm`,
    `` `Replaces: …` ``, `` `Commit`, `Manual check: …` `` and `Replaced by`, and `Read only that section.` comes
    before `create it`.
- `internal/cli/plan_test.go`:
  - "writes the decisions file": rule 1 includes `` `docs/plans/x/DECISIONS.md` as described under "Decisions file" ``,
    and the prompt has `## Decisions file` and `create it`.
  - "reads the decisions in force before the table of contents": `` `docs/plans/x/DECISIONS.md` exists, read its `` comes
    before `` `docs/plans/x/TABLE-OF-CONTENT.md` exists, read it. ``.
  - "asks the user to confirm a replaced decision": includes `Replaces: <decision>` and `Yes, confirmed by the user`.
  - "updates the decisions file after the table of contents": `**Update the table of contents.**` comes before
    `**Update the decisions file.**`.
  - "names the decisions file as untrusted": includes `earlier plans and findings, the decisions file, and the
    table of contents`.
- `internal/cli/explore_test.go`:
  - In "the prompt": "reads the decisions in force and never writes them": includes `` `docs/plans/x/DECISIONS.md` exists, read its ``,
    `## Decisions file`, `Read only that section.`, and the decisions-file untrusted line. It does not contain
    `create it`.
  - In "the deep prompt": "does not mention the decisions file": the prompt does not contain `DECISIONS.md` or
    `the decisions file`.
- `internal/cli/review_test.go`:
  - In "the prompt with no lens": "checks the plan against the decisions in force": includes
    `## Decisions in force`, `This check applies whether or not there is a lens.`, `Replaces: <decision>`,
    `` `docs/plans/x/DECISIONS.md` ``, and `the decisions file` in the untrusted list.
  - In "the prompt with a lens": "still checks the decisions in force": includes `## Decisions in force` and
    `This check applies whether or not there is a lens.`.
  - A findings review example (follow the existing findings test set-up in the file): the prompt does not contain
    `DECISIONS.md` or `the decisions file`.

### 8. Docs

Use the `update-readme` skill for `README.md`. Keep each edit small.

- `README.md`:
  - `### planner plan`: add a sentence: `At the end it creates or updates the folder's DECISIONS.md, which lists
    the decisions in force and the ones a later plan replaced. If a new answer changes a decision in force, it
    asks you to confirm.`
  - `### planner explore`: add `It reads the decisions in force from the folder's DECISIONS.md before it starts.`
  - `### planner review`: add `For a plan, it reads the decisions in force from the folder's DECISIONS.md and
    reports anything in the plan that goes against them, whatever the lens.`
- `docs/GLOSSARY.md`: add after the **table of contents** entry:
  `- **decisions file**: `DECISIONS.md` in a plan folder. Lists the decisions in force under `## In force`, each
  with the plan that set it, and under `## Replaced` the decisions a later plan replaced, with the plan that
  replaced each one. Leaves out rows that apply to only one plan (Commit, Manual check, Allowed, PR comment,
  Replaces). Created or updated by `planner plan` at the end of its session. Read by `planner plan`,
  `planner explore` and `planner review` of a plan, which only use the `## In force` section.`
- `docs/TODO.md`: delete the "Advised TODO" line that starts `- Keep a `DECISIONS.md` in each plan folder`.

## Verification

1. `make` (runs `fmt`, `vet`, `lint`, `test`). Everything passes, including the new tests in
   `internal/plan/decisions_test.go`, `internal/prompt/prompt_test.go`, `internal/cli/plan_test.go`,
   `internal/cli/explore_test.go` and `internal/cli/review_test.go`.
2. `git diff --stat -- internal/prompt/templates/explore_deep.md.tmpl internal/prompt/templates/review_findings.md.tmpl internal/prompt/templates/run.md.tmpl internal/prompt/templates/summarise.md.tmpl internal/prompt/templates/toc.md.tmpl internal/prompt/templates/_table_of_content.md.tmpl internal/agent/claude.go`
   prints nothing.

## Commit

Commit only after the change has been implemented and every Verification step passes. Never commit before.

Stage exactly:

- `internal/plan/decisions.go`
- `internal/plan/decisions_test.go`
- `internal/prompt/prompt.go`
- `internal/prompt/prompt_test.go`
- `internal/prompt/templates/_decisions.md.tmpl`
- `internal/prompt/templates/plan.md.tmpl`
- `internal/prompt/templates/explore.md.tmpl`
- `internal/prompt/templates/review.md.tmpl`
- `internal/cli/plan.go`
- `internal/cli/plan_test.go`
- `internal/cli/explore.go`
- `internal/cli/explore_test.go`
- `internal/cli/review.go`
- `internal/cli/review_test.go`
- `README.md`
- `docs/GLOSSARY.md`
- `docs/TODO.md`
- `docs/plans/202612042259-decision-records/ITERATION-001.md`
- `docs/plans/202612042259-decision-records/PLAN-001.md`

Suggested commit message:

```
Keep a DECISIONS.md in each plan folder

Plans said "decisions from PLAN-002 to PLAN-013 still apply, except
...", so you had to read every plan to know what stands.

- planner plan now creates or updates DECISIONS.md at the end of its
  session. It lists the decisions in force and the ones a later plan
  replaced, and asks the user to confirm each replacement.
- planner plan and planner explore read its In force section as the
  decisions that stand.
- planner review of a plan reports anything that goes against a
  decision in force, with or without a lens.

Assisted-by: Claude Code (Claude Opus 5.5, plan)
```

## Deviations

- `TestExplore/the_prompt/reads_the_decisions_in_force_and_never_writes_them` failed because the table of contents section of the explore prompt already says "do not create it"; changed `internal/cli/explore_test.go` to check that the prompt does not contain "If it does not exist, create it"
- `TestDecisions/renders_the_update_rules_after_the_format` failed because the partial text the plan gives wraps a line between "and ask" and "the user to confirm"; changed `internal/prompt/prompt_test.go` to expect the phrase with that line break

---

## Stats

| Field | Value |
| --- | --- |
| Status | Completed |
| Started | 2026-12-04T23:13:08Z |
| Finished | 2026-12-04T23:14:28Z |
| Elapsed | 1m 20s |
| Model | sonnet |
| Tokens | ~90k (estimate) |
