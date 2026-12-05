# Decisions — 202612051739-next-command-improvments

## In force

| Decision | Choice | Set in |
| --- | --- | --- |
| How the issue is passed | Optional second positional argument: `planner next <plan-folder> [<issue>]`, matching `planner feedback <plan-folder> <pr>` | PLAN-001 |
| Accepted issue forms | Anything `gh issue view` accepts (a URL or a number); planner passes it through unchanged and does not validate it | PLAN-001 |
| Iteration file layout | `# Issue #<number>: <title>`, blank line, `<url>`, blank line, then the body with every line prefixed `> ` (as the feedback file quotes comments) | PLAN-001 |
| Empty or whitespace-only body | Write the heading and URL only, with no quoted section; not an error | PLAN-001 |
| Instruction line | None. No line such as "Address the issue below." | PLAN-001 |
| Plan after writing | No. `next` writes the file and prints its path, as today; it does not run the plan agent | PLAN-001 |
| Where the code lives | A new `internal/next` package that represents the whole `next` command behaviour: fetching and rendering the issue and creating the iteration file. `internal/cli/next.go` only parses arguments, calls it and prints the path | PLAN-001 |
| Docs | Update the `planner next` line in `Usage` (`internal/cli/root.go`) and the `### planner next` section of `README.md` | PLAN-001 |

## Replaced

None.
