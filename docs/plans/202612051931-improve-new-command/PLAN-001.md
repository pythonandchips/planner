# PLAN-001 — Create DECISIONS.md and TABLE-OF-CONTENT.md with `planner new`

`planner new` creates a plan folder with an empty `ITERATION-001.md`. Make it also create an empty
`DECISIONS.md` and an empty `TABLE-OF-CONTENT.md` in the new folder. The command still prints only the
`ITERATION-001.md` path. Update the command's help text and `README.md` to say so, and add a project TODO to
change the prompts so they always update `TABLE-OF-CONTENT.md`, since it now always exists. The prompts
themselves are not changed in this plan.

## Decisions (resolved, do not revisit)

| Decision | Choice |
| --- | --- |
| Decisions file name | `DECISIONS.md` (the existing `plan.DecisionsFile`), not `DECISION.md` as written in the brief |
| Content of the new files | Empty, 0 bytes, like `ITERATION-001.md` |
| Output of `planner new` | Unchanged: prints only the `ITERATION-001.md` path |
| Docs | Update the `new` command's `Short` text, the intro sentence on line 3 of `README.md` and the `### planner new` section of `README.md` |
| TODO | Append to the end of the top `# TODO` list in `docs/TODO.md`: "Update the plan, explore, review and run prompts to always update `TABLE-OF-CONTENT.md` (and expect `DECISIONS.md`), since `planner new` now always creates them, instead of only when the file exists." |
| Tests | Two new examples in `internal/cli/new_test.go`: the empty files are created in the default folder and in a `--dir` folder |
| Commit | Yes |

## Files to create / change

- `internal/cli/new.go` — write the two extra empty files; new `Short` text
- `internal/cli/new_test.go` — two new examples
- `README.md` — line 3 intro and `### planner new` section
- `docs/TODO.md` — one new bullet

## Implementation

### 1. `internal/cli/new.go`

- Change `Short` to:
  `"Create a plan folder with an empty ITERATION-001.md, DECISIONS.md and TABLE-OF-CONTENT.md, and print the ITERATION-001.md path"`.
- Replace the single `os.WriteFile(pathnamePlus(path, firstIteration), nil, 0o644)` call with a loop that
  writes an empty file for each of `firstIteration`, `plan.DecisionsFile` and `plan.TOCFile`, in that order,
  returning the first error:

  ```go
  for _, name := range []string{firstIteration, plan.DecisionsFile, plan.TOCFile} {
  	if err := os.WriteFile(pathnamePlus(path, name), nil, 0o644); err != nil {
  		return err
  	}
  }
  ```

- Leave the printed output (`pathnamePlus(folder, firstIteration)`) and everything else as it is. `Usage` in
  `internal/cli/root.go` does not change.

### 2. `internal/cli/new_test.go`

Add, after "creates an empty ITERATION-001.md in the --dir folder", using the existing `assertEmptyFile`
helper:

- `t.Run("creates an empty DECISIONS.md and TABLE-OF-CONTENT.md in the plan folder", …)`: run
  `new Hello`, require exit 0, then `assertEmptyFile` on
  `docs/plans/202610271216-hello/DECISIONS.md` and `docs/plans/202610271216-hello/TABLE-OF-CONTENT.md`
  (each joined onto `h.dir` with `filepath.Join`).
- `t.Run("creates an empty DECISIONS.md and TABLE-OF-CONTENT.md in the --dir folder", …)`: run
  `new --dir work Hello`, require exit 0, then `assertEmptyFile` on `work/202610271216-hello/DECISIONS.md`
  and `work/202610271216-hello/TABLE-OF-CONTENT.md`.

Existing tests stay as they are (stdout still shows only the `ITERATION-001.md` path).

### 3. `README.md` (follow the repo's `update-readme` skill)

- Line 3: change `Start with `planner new <name>`, which creates a plan folder with an empty `ITERATION-001.md`, and write the task's brief in it.`
  to `Start with `planner new <name>`, which creates a plan folder with an empty `ITERATION-001.md`, `DECISIONS.md` and `TABLE-OF-CONTENT.md`, and write the task's brief in `ITERATION-001.md`.`
- `### planner new`: change `Creates a plan folder under `docs/plans/` with an empty `ITERATION-001.md` in it, and prints the file's path.`
  to `Creates a plan folder under `docs/plans/` with an empty `ITERATION-001.md`, `DECISIONS.md` and `TABLE-OF-CONTENT.md` in it, and prints the path of `ITERATION-001.md`.`
- Leave the examples unchanged.

### 4. `docs/TODO.md`

Append this bullet as the last item of the top `# TODO` list (after the "Record usage stats …" bullet, before
`## Advised TODO.`):

```
- Update the plan, explore, review and run prompts to always update `TABLE-OF-CONTENT.md` (and expect `DECISIONS.md`), since `planner new` now always creates them, instead of only when the file exists.
```

## Verification

1. `make` — runs the `gofmt` check, `go vet`, `golangci-lint` and `go test ./...`; all must pass, including
   the two new examples in `internal/cli/new_test.go`.

Do not add `go install` or any step that writes outside the repository.

## Commit

Commit only after the change has been implemented and every Verification step passes. Never commit before.

Stage exactly:

- `internal/cli/new.go`
- `internal/cli/new_test.go`
- `README.md`
- `docs/TODO.md`
- `docs/plans/202612051931-improve-new-command/ITERATION-001.md`
- `docs/plans/202612051931-improve-new-command/PLAN-001.md`
- `docs/plans/202612051931-improve-new-command/DECISIONS.md`

Suggested commit message:

```
Create DECISIONS.md and TABLE-OF-CONTENT.md with planner new

The table of contents was only written when asked for, but every
plan folder ended up with one, and the decisions file is written by
the first plan anyway.

- planner new now creates an empty DECISIONS.md and
  TABLE-OF-CONTENT.md next to ITERATION-001.md. It still prints only
  the ITERATION-001.md path.
- Add a TODO to make the prompts always update TABLE-OF-CONTENT.md.

Assisted-by: Claude Code (Claude Opus 5.5, plan)
```

---

## Stats

| Field | Value |
| --- | --- |
| Status | Completed |
| Started | 2026-12-05T19:43:43Z |
| Finished | 2026-12-05T19:44:01Z |
| Elapsed | 0m 18s |
| Model | sonnet |
| Tokens | ~40k (estimate) |
