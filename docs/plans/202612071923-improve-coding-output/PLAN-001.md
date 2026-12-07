# PLAN-001 — Ask for minimal code that follows architecture guidance

Add one rule to each of the plan, run and review prompts. The plan prompt gets rule 4: plan only the minimal code
that achieves the brief, following the repository's architecture guidance. The run prompt gets rule 11: write the
minimal code for each step, following that guidance where the plan leaves a choice open. The review prompt's
default checklist (used when there is no `--lens`) gets item 6: check that the code the plan asks for is simple and
follows that guidance. Each change gets one test. No other prompt, no Go code outside the tests, and no docs change.

## Decisions (resolved, do not revisit)

| Decision | Choice |
| --- | --- |
| What "architecture guidance" points at | The repository's own guidance, named in the text as `CLAUDE.md`, `AGENTS.md`, architecture decision records and skills. No new file or code finds it |
| Place in the plan prompt | New rule 4 at the end of `## Rules` in `internal/prompt/templates/plan.md.tmpl` |
| Place in the run prompt | New rule 11 at the end of `## Rules` in `internal/prompt/templates/run.md.tmpl`, so existing rule numbers do not shift |
| Place in the review prompt | New item 6 in the default `Check that:` list of `internal/prompt/templates/review.md.tmpl`. A `--lens` review does not get it. `review_findings.md.tmpl` does not change |
| Wording | Exactly the texts given under Implementation |
| Tests | One example per prompt in `internal/cli/plan_test.go`, `internal/cli/run_test.go` and `internal/cli/review_test.go`, plus a review example that a `--lens` prompt leaves the item out |
| Docs | No change to `README.md` or `docs/TODO.md` |
| DECISIONS.md rows | None kept: every decision here is recorded in the templates once the plan runs |
| Commit | Yes |

## Files to create / change

- `internal/prompt/templates/plan.md.tmpl` — add rule 4
- `internal/prompt/templates/run.md.tmpl` — add rule 11
- `internal/prompt/templates/review.md.tmpl` — add checklist item 6
- `internal/cli/plan_test.go` — one new example
- `internal/cli/run_test.go` — one new table case
- `internal/cli/review_test.go` — two new examples

## Implementation

Keep the templates' existing wrapping style (lines of about 55 characters, continuation lines indented to the text
of the item). The tests below match text within single lines, so wrap the new text exactly as shown.

### 1. `internal/prompt/templates/plan.md.tmpl`

After rule 3 (which ends `without that row.`) and before the blank line and `## Untrusted content`, add:

```
4. Plan only the minimal code that achieves the brief.
   Do not plan features, options, abstractions or
   refactors the brief does not ask for. Follow the
   architecture guidance in the repository, such as
   `CLAUDE.md`, `AGENTS.md`, architecture decision
   records and skills.
```

### 2. `internal/prompt/templates/run.md.tmpl`

After rule 10 (which ends `carry text from people outside the project.`) and before the blank line and
`## Untrusted content`, add:

```
11. Write the minimal code that does each step. Follow
    the architecture guidance in the repository, such
    as `CLAUDE.md`, `AGENTS.md`, architecture decision
    records and skills, where the plan leaves a choice
    open. The plan's decisions still come first, as
    rule 2 says.
```

### 3. `internal/prompt/templates/review.md.tmpl`

In the `{{else}}Check that:` list, after item 5 (`5. The plan does not miss risks or regressions.`) and before
`{{end}}`, add:

```
6. The code the plan asks for is simple: the minimal
   change that achieves its scope, with no features,
   options, abstractions or refactors it does not
   need, and it follows the architecture guidance in
   the repository, such as `CLAUDE.md`, `AGENTS.md`,
   architecture decision records and skills.
```

`{{end}}` stays on its own line straight after the new item, as it is now after item 5.

### 4. `internal/cli/plan_test.go`

After the example "checks with the user before adding a manual verification step", add:

```go
t.Run("asks for minimal code that follows the architecture guidance", func(t *testing.T) {
	h := withIteration(t, "ITERATION-001.md")

	assertIncludes(t, h.prompt("plan", iteration), "4. Plan only the minimal code that achieves the brief.",
		"architecture guidance in the repository, such as")
})
```

### 5. `internal/cli/run_test.go`

In the table of prompt cases (the one holding "keeps the plan and review attribution and adds its own"), add after
that case:

```go
{"writes minimal code that follows the architecture guidance", []string{
	"11. Write the minimal code that does each step. Follow",
	"the architecture guidance in the repository, such"}},
```

### 6. `internal/cli/review_test.go`

In the "the prompt" group without a lens, after "has the general checklist and the report sections", add:

```go
t.Run("checks that the code is simple and follows the architecture guidance", func(t *testing.T) {
	assertIncludes(t, prompt(t), "6. The code the plan asks for is simple: the minimal",
		"need, and it follows the architecture guidance in")
})
```

In the "the prompt with a lens" group, after "narrows the review to the lens", add:

```go
t.Run("leaves out the simplicity check", func(t *testing.T) {
	assert.NotContains(t, run(t, setup(t), "--lens", "check security", plan).Prompt,
		"6. The code the plan asks for is simple")
})
```

## Verification

1. `make` — runs the `gofmt` check, `go vet`, `golangci-lint` and `go test ./...`; all must pass, including the
   four new examples.

Do not add `go install` or any step that writes outside the repository.

## Commit

Commit only after the change has been implemented and every Verification step passes. Never commit before.

Stage exactly:

- `internal/prompt/templates/plan.md.tmpl`
- `internal/prompt/templates/run.md.tmpl`
- `internal/prompt/templates/review.md.tmpl`
- `internal/cli/plan_test.go`
- `internal/cli/run_test.go`
- `internal/cli/review_test.go`
- `docs/plans/202612071923-improve-coding-output/ITERATION-001.md`
- `docs/plans/202612071923-improve-coding-output/PLAN-001.md`
- `docs/plans/202612071923-improve-coding-output/DECISIONS.md`
- `docs/plans/202612071923-improve-coding-output/TABLE-OF-CONTENT.md`

Suggested commit message:

```
Ask plan, run and review for minimal code

Agents planned and wrote more code than a task needed, and ignored
the repository's own architecture guidance.

- The plan prompt asks for only the minimal code that achieves the
  brief, following CLAUDE.md, AGENTS.md, decision records and skills.
- The run prompt asks for the minimal code for each step, following
  that guidance where the plan leaves a choice open.
- The review prompt's default checklist checks that the planned code
  is simple and follows that guidance.

Assisted-by: Claude Code (Claude Opus 5.5, plan)
```

---

## Stats

| Field | Value |
| --- | --- |
| Status | Completed |
| Started | 2026-12-07T19:35:06Z |
| Finished | 2026-12-07T19:35:28Z |
| Elapsed | 0m 22s |
| Model | sonnet |
| Tokens | ~45k (estimate) |
