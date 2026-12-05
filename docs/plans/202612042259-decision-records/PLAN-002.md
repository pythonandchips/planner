# PLAN-002 — Keep only lasting decisions in DECISIONS.md

Add a rule to the plan prompt's DECISIONS.md update rules so the file holds only decisions that constrain work
beyond one plan and are not recorded in code, docs or issues, and loses them once they are. The plan agent
proposes which rows the rule leaves out or removes, asks the user with its other step 2 questions, and acts only
on the rows the user confirms. This applies to the new plan's rows, to rows backfilled from earlier plans, and to
rows already in force. The plan's own Decisions table still records every question. The change is limited to the
update block of `internal/prompt/templates/_decisions.md.tmpl` (rendered only for `planner plan`) and its test.

## Decisions (resolved, do not revisit)

| Decision | Choice |
| --- | --- |
| Rule wording | The brief's wording, verbatim: "Add a decision only if it constrains work beyond this plan and isn't recorded in code, docs or issues. Remove it once it is." |
| Where the rule applies | Only to which rows go into DECISIONS.md. The plan's own Decisions table still records every question and answer |
| Rows copied from a plan | Only rows that pass the rule, after the user confirms which rows it leaves out. Rows that apply only to one plan (`Commit`, `Manual check: …`, `Allowed: …`, `PR comment: …`, `Replaces: …`) are always left out |
| Own plan's rows | The plan agent proposes which of its plan's rows the rule leaves out and asks the user with its other step 2 questions. Rows the user does not confirm are added |
| DECISIONS.md missing | `planner plan` creates it. If the folder has other `PLAN-*.md` files, it first builds the tables from their Decisions tables, keeping only rows that pass the rule, after the user confirms which rows it leaves out |
| Removing rows in force | The plan agent proposes the `## In force` rows now recorded in code, docs or issues, asks the user with its other step 2 questions, and deletes only the confirmed rows. They do not move to `## Replaced` |
| What "issues" means | No lookups outside the repository: the agent judges from the repository's files and the brief. "issues" stays in the rule text |
| Tests | Extend `TestDecisions` in `internal/prompt/prompt_test.go` only |
| Docs | No doc changes |
| Replaces: Rows copied from a plan | Yes, confirmed by the user |
| Replaces: DECISIONS.md missing | Yes, confirmed by the user |
| Commit | Yes |

## Files to create / change

Change:

- `internal/prompt/templates/_decisions.md.tmpl`: the `{{if .Update}}` block only.
- `internal/prompt/prompt_test.go`: `TestDecisions`.

Do not change any other file. In particular `plan.md.tmpl`, `explore.md.tmpl`, `review.md.tmpl`,
`internal/prompt/prompt.go`, `internal/cli/*`, `README.md` and `docs/GLOSSARY.md` stay as they are.

## Implementation

### 1. `internal/prompt/templates/_decisions.md.tmpl`

Keep everything before `{{if .Update}}` and the closing `{{end}}` exactly as it is. Replace the text between
them with this, keeping these exact line breaks (the test matches whole lines):

```
{{if .Update}}
Update `{{.DecisionsFile}}` when this prompt says to.

Add a decision only if it constrains work beyond
this plan and isn't recorded in code, docs or
issues. Remove it once it is. Judge this from the
repository's files and the brief only. Propose
each row this rule leaves out or removes, and ask
the user to confirm with your other questions in
step 2. Act only on the rows they confirm.

- If it does not exist, create it. When the folder
  has `PLAN-*.md` files other than the one you
  wrote, first build both tables from their
  Decisions tables, in plan number order. Propose
  which earlier rows a later plan replaced, and ask
  the user to confirm with your other questions in
  step 2. Put only the rows they confirm under
  `## Replaced`. Leave out the earlier rows the
  user confirms the rule leaves out.
- Add each row of your plan's Decisions table under
  `## In force`, with your plan in `Set in`, except
  the rows the user confirms the rule leaves out.
  Always leave out the rows that apply only to one
  plan: `Commit`, `Manual check: …`, `Allowed: …`,
  `PR comment: …` and `Replaces: …`. Your plan's
  own Decisions table still records every row.
- Delete each row under `## In force` that the user
  confirms is now recorded in code, docs or issues.
- For each `Replaces: <decision>` row in your plan,
  move that decision's row from `## In force` to
  `## Replaced`, with its choice as `Old choice` and
  your plan in `Replaced by`.
- Leave every other row as it is. Write "None." under
  a section with no rows instead of the table.
{{end}}
```

The line `  `PR comment: …` and `Replaces: …`. Your plan's` keeps `` `Replaces: …` ``, and the lines
`  which earlier rows a later plan replaced, and ask` / `  the user to confirm with your other questions in`
keep the `and ask\n  the user to confirm` break, so the existing assertions in `TestDecisions` still pass.

### 2. `internal/prompt/prompt_test.go`

In `TestDecisions`:

- "renders the format without update rules": add
  `assert.NotContains(t, section, "Add a decision only if it constrains work beyond")`.
- "renders the update rules after the format": add these strings to the `[]string` the loop checks:
  - `"Add a decision only if it constrains work beyond\nthis plan and isn't recorded in code, docs or\nissues. Remove it once it is."`
  - `"repository's files and the brief only."`
  - `"step 2. Act only on the rows they confirm."`
  - `"own Decisions table still records every row."`
  - `"confirms is now recorded in code, docs or issues."`
- Add a new example "puts the rule before the update steps": render with `true` and
  `assert.Less(t, strings.Index(section, "Add a decision only if"), strings.Index(section, "- If it does not exist, create it."))`.

## Verification

1. `make` (runs `fmt`, `vet`, `lint`, `test`). Everything passes, including `TestDecisions` and the existing
   `internal/cli/plan_test.go`, `explore_test.go` and `review_test.go` examples.
2. `git diff --name-only` lists only `internal/prompt/templates/_decisions.md.tmpl` and
   `internal/prompt/prompt_test.go` outside `docs/plans/202612042259-decision-records/`.

## Commit

Commit only after the change has been implemented and every Verification step passes. Never commit before.

Stage exactly:

- `internal/prompt/templates/_decisions.md.tmpl`
- `internal/prompt/prompt_test.go`
- `docs/plans/202612042259-decision-records/ITERATION-002.md`
- `docs/plans/202612042259-decision-records/PLAN-002.md`
- `docs/plans/202612042259-decision-records/DECISIONS.md`

Suggested commit message:

```
Keep only lasting decisions in DECISIONS.md

DECISIONS.md filled up with rows such as file lists, test names and
doc edits that only mattered to one plan, or that the code already
records.

- The plan prompt now adds a decision only if it constrains work
  beyond the plan and isn't recorded in code, docs or issues, and
  removes it once it is.
- The plan agent proposes each row the rule leaves out or removes,
  including backfilled rows, and acts only on the ones the user
  confirms. The plan's own Decisions table still records every row.

Assisted-by: Claude Code (Claude Opus 5.5, plan)
```

---

## Stats

| Field | Value |
| --- | --- |
| Status | Completed |
| Started | 2026-12-05T21:23:28Z |
| Finished | 2026-12-05T21:23:45Z |
| Elapsed | 17s |
| Model | sonnet |
| Tokens | ~45k (estimate) |
