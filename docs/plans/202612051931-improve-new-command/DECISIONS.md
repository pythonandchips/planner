# Decisions — 202612051931-improve-new-command

## In force

| Decision | Choice | Set in |
| --- | --- | --- |
| Decisions file name | `DECISIONS.md` (the existing `plan.DecisionsFile`), not `DECISION.md` as written in the brief | PLAN-001 |
| Content of the new files | Empty, 0 bytes, like `ITERATION-001.md` | PLAN-001 |
| Output of `planner new` | Unchanged: prints only the `ITERATION-001.md` path | PLAN-001 |
| Docs | Update the `new` command's `Short` text, the intro sentence on line 3 of `README.md` and the `### planner new` section of `README.md` | PLAN-001 |
| TODO | Append to the end of the top `# TODO` list in `docs/TODO.md`: "Update the plan, explore, review and run prompts to always update `TABLE-OF-CONTENT.md` (and expect `DECISIONS.md`), since `planner new` now always creates them, instead of only when the file exists." | PLAN-001 |
| Tests | Two new examples in `internal/cli/new_test.go`: the empty files are created in the default folder and in a `--dir` folder | PLAN-001 |

## Replaced

None.
