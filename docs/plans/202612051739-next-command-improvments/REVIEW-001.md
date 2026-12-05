# REVIEW-001 — docs/plans/202612051739-next-command-improvments/PLAN-001.md

## Summary

The plan is accurate, complete and in a workable order. Its decisions match `DECISIONS.md`, and every file, type,
function and string it names matches the code. The change is already in the working tree at HEAD (commit
`8c40ca3`): `internal/next/next.go`, `internal/cli/next.go`, `internal/cli/root.go:23`,
`internal/cli/root_test.go:71-90`, `README.md:50-57` and both test files follow the plan step for step. So this
review checks the plan against what was built. The main gap is in the tests: nothing proves that a failed gh call
writes no file, although the plan promises it. The other concerns are small.

Checked and found correct:

- `plan.NextIteration` exists at `internal/plan/iteration.go:14` and returns the next `ITERATION-<NNN>.md` path,
  as `Create` needs.
- `gh.Client.JSON` (`internal/gh/gh.go:21-34`) returns `gh.NotInstalled` (`gh.go:13`) or `gh failed: <stderr>`,
  so passing the error through unchanged (plan step 1) gets gh's own message to the user.
- `rubyWhitespace` is `" \t\n\v\f\r\x00"` at `internal/feedback/pullrequest.go:175`, as the plan says. The new
  local constant at `internal/next/next.go:26` has the same value.
- The rendered example in step 1 is what `Markdown` (`internal/next/next.go:38-49`) produces. Tracing
  `"Users need to log in.\r\n\r\nUse OAuth.  \n"` through it gives exactly the string in the plan.
- `make` runs `check`, which is `fmt vet lint test` (`Makefile:2-10`), as the Verification section says. The plan
  adds no `go install` step, which follows `.claude/skills/verify-planner/SKILL.md`.
- Decisions in force: the plan breaks none of the eight decisions in `DECISIONS.md` `## In force`.

## High-confidence findings

1. **Nothing tests the promise that a failed gh call writes no file.** Step 2 says "On a gh error no file is
   written", and line 148 says "Any gh-failure path is covered by the package test; the CLI fake does not need an
   error mode." The package test only checks that `Fetch` returns gh's error (`internal/next/next_test.go:47-53`).
   "No file is written" depends on the CLI calling `Fetch` before `Create` (`internal/cli/next.go:30-37`), and no
   test checks that order. If someone moved `next.Create` above the fetch, every test would still pass and
   `planner next <folder> <bad-issue>` would leave an empty `ITERATION-<NNN>.md` behind. The next run would then
   skip a number. The CLI `fakeGH` (`internal/cli/root_test.go:71-90`) cannot return an error. Fix: add an `err`
   field to it, plus a CLI case "raises gh's error and writes no file". That case should assert the `[planner] gh
   failed: …` message and that `ITERATION-002.md` does not exist.

   **Applied:** Step 4 gives `fakeGH` an `err` field, step 5 adds the CLI case "raises gh's error and writes no file", and the "CLI fake does not need an error mode" line is replaced.

## Lower-confidence concerns

1. **The usage-error cases with an option never reach the plan's own `-` check.** The plan adds `next --dir
   folder` and `next folder --issue` to prove that "any argument starts with `-`" is a usage error (step 2,
   step 5). Cobra treats both as unknown flags and returns `UsageError` from `SetFlagErrorFunc`
   (`internal/cli/root.go:110`) before `RunE` runs. So the `slices.ContainsFunc(args, isOption)` check at
   `internal/cli/next.go:21-22` is not covered. Only a bare `-` or arguments after `--` (for example
   `next folder -- -x`) reach it. Behaviour is still correct, but the test does not prove what its name says.

2. **Trimming the body removes the first line's leading indentation.** `Markdown` trims `rubyWhitespace` from
   both ends of the whole body (`internal/next/next.go:40`). An issue body that starts with an indented code
   block or indented text loses that indentation on its first line only. `feedback` has the same behaviour
   (`internal/feedback/pullrequest.go:303`), so this is consistent. Trimming only leading blank lines, rather
   than all leading whitespace, would keep the indentation. Worth a decision if issue bodies often start with
   code.

3. **Nothing runs the real `gh issue view` output.** Both fakes return a hand-built map. If gh's JSON did not
   match the `Issue` struct tags, for example a missing `url` field, `make` would still pass. `number`, `title`,
   `body` and `url` are documented `gh issue view --json` fields, so the risk is low. An optional manual check,
   `planner next <tmp-folder-in-repo> <a real issue>`, would close it without writing outside the repository.

4. **The Commit section does not stage the review file.** "Stage exactly" (PLAN-001.md:175-186) lists
   `ITERATION-001.md`, `PLAN-001.md` and `DECISIONS.md`, but not `REVIEW-001.md`. If reviews are meant to be
   committed with the plan, this file will be left untracked. If they are not, ignore this.

5. **"As the feedback file quotes comments" is only partly true.** The Iteration file layout decision says the
   body is quoted "as the feedback file quotes comments". `feedback` indents its quotes under a list item with
   `"  > "` (`internal/feedback/pullrequest.go:305`). `next` uses `"> "` at the left margin. The plan's own spec
   and example are clear, so a developer would not get it wrong, but the comparison could mislead.

## Top recommendations

1. Give the CLI `fakeGH` an error mode and add a `next` test proving that a gh failure prints gh's message and
   creates no `ITERATION-<NNN>.md`.

   **Applied:** Step 4 gives `fakeGH` an `err` field, and step 5 adds the CLI case "raises gh's error and writes no file".
2. Add a usage case that reaches the `-` check in `RunE`, such as `next folder -- -x`, or rename the test so it
   does not claim to cover it.
3. Decide whether the issue body's leading indentation should survive, and say so in the plan.
4. Say whether `REVIEW-001.md` should be staged in the Commit section.
