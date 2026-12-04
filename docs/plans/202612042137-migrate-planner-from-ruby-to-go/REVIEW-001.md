# REVIEW-001 — docs/plans/202612042137-migrate-planner-from-ruby-to-go/PLAN-001.md

## Summary

The plan is thorough and most of its claims about the Ruby code are accurate: the argv in `agents/claude.rb`, the
JSON key order of the spike agents and deep settings, the ERB control-tag list, the `LatestFile` ordering, the
`String#succ` naming, the `Slug` rules, the `gh` error messages and the feedback filtering all match the source. The
problems are in the details around it. One copy command in step 11 will fail. The Ruby behaviour for `--help` is
described wrongly, and cobra adds a `-v` flag that the plan does not list as a deviation. The cobra wiring for no
arguments, unknown commands and `skills` is left unstated, and cobra's defaults do the wrong thing there. The Commit
and Verification sections also have gaps: a review file the staging list does not cover, a "before" state that is
never recorded, and a no-writes-outside-the-workspace rule that the plan's own steps break.

## High-confidence findings

1. **Step 11's `examples/plans` copy fails.** `PLAN-001.md:350` runs
   `cp planner-ruby/docs/examples/plans planner-go/docs/archive/examples/plans`. `planner-ruby/docs/examples/plans`
   is a single file (an old bash `plans` script, `planner-ruby/docs/examples/plans:1-115`), not a folder, and
   nothing creates `planner-go/docs/archive/examples/` first. `cp` fails with "No such file or directory". Add
   `mkdir -p planner-go/docs/archive/examples` before it. Line 97 also says "Use `cp -R` for the copies", which
   conflicts with this plain `cp`.

   **Applied:** Step 11 now runs `mkdir -p planner-go/docs/archive/examples` first and notes that `examples/plans` is a single file; the intro says to use `cp -R` for folders and `cp` for files.

2. **Known deviation 1 describes Ruby's `--help` wrongly.** `PLAN-001.md:53-54` says `--help`/`-h` "were usage
   errors" in Ruby. Every command that builds an `OptionParser` (`new.rb:40-42`, `run.rb:58-61`,
   `review.rb:83-86`, `explore.rb:86-89`, `summarise.rb:78-81`, `toc.rb:44`, `skills/install.rb:28-31`) gets
   OptionParser's built-in `--help`. It prints OptionParser's own summary to stdout and calls `exit` (status 0).
   `SystemExit` is not a `Planner::Error`, so `cli.rb:41-46` does not catch it. Only the top level, `plan`, `next`,
   `feedback` and `skills list` give USAGE for `--help`. The behaviour still changes, because the help text
   changes, but the ADR's Consequences section (step 11) and the decision on line 23 should describe it correctly.

   **Applied:** Known deviation 1 now says only the top level, `plan`, `next`, `feedback` and `skills list` gave usage errors, and that the flag-taking commands already printed OptionParser help and exited 0 (the ADR lists this deviation).

3. **Cobra adds `-v`, which the plan does not list as a deviation.** Setting `Version: "0.2.0"` (`PLAN-001.md:253`)
   makes cobra register `--version` with the shorthand `-v` whenever the root has no `-v` flag. `planner -v` will
   then print the version and exit 0. In Ruby it prints USAGE and exits 1 (`cli.rb:38`). Either list it as
   deviation 5 (and in the ADR) or register the version flag yourself without a shorthand.

   **Applied:** Step 8 now registers the `--version` flag itself with no shorthand, so `planner -v` stays a usage error; a Go test and a `-v` parity case check this.

4. **The cobra wiring for bad top-level and `skills` usage is not specified, and cobra's defaults get it
   wrong.** `PLAN-001.md:256` says "no args or an unknown command is a `UsageError`", and line 266 says "any bad
   usage under `skills` prints the skills USAGE". It does not say how. With cobra's defaults:
   - `planner` with no args: a root without `Run` prints help and exits 0.
   - `planner bogus`: cobra returns a plain `unknown command "bogus" for "planner"` error, not a `UsageError`, so
     the error mapping on line 257 would print `[planner] unknown command …`.
   - `planner skills` and `planner skills bogus`: `skills` has subcommands and no `Run`, so cobra returns
     `flag.ErrHelp`. It prints the skills help and exits 0.
   - A flag error under `skills install` goes to the root's `SetFlagErrorFunc` (line 255), which gives the root
     USAGE, not the skills USAGE (`skills.rb:22-25`).

   The specs would catch these (`cli_spec.rb:14-32`), but the plan should say how to build it. Give the root and
   `skills` a `RunE` and an `Args` function that return `UsageError`, and give `skills` its own `SetFlagErrorFunc`
   that returns `UsageError{Usage: skillsUsage}`.

   **Applied:** Step 8 now gives the root and `skills` `Args: cobra.ArbitraryArgs` plus a `RunE` that returns `UsageError`, gives `skills` its own `SetFlagErrorFunc`, makes every `UsageError` under `skills` carry the skills USAGE, and adds Go tests for these cases.

5. **The commit staging list leaves out files that will be in the plan folder.** `PLAN-001.md:427-430` lists the
   plan folder's contents as `ITERATION-001.md`, `PLAN-001.md` and `parity.rb`, and says `git status --short` must
   show no other untracked file. This review (`REVIEW-001.md`) will be in the folder by then, and so will any later
   review or a `TABLE-OF-CONTENT.md`. As written, the developer cannot tell whether to stage them or stop. Say
   "every file in the plan folder" or name `REVIEW-*.md`.

   **Applied:** The Commit section now stages every file in the plan folder, including any `REVIEW-*.md` and `TABLE-OF-CONTENT.md`.

6. **Verification step 7 compares against a state that is never recorded.** `PLAN-001.md:418` says
   `git status --short` in `planner-ruby` must show "the same output as before the run". No step captures that
   output first. Add a step 0 before Implementation that saves it, for example to a scratch file outside both
   repos, or require the output to be empty if that is the expected state.

   **Applied:** A new step 0 records `planner-ruby`'s `git status --short` output in the session, and Verification step 7 compares against it.

7. **The plan breaks its own "no writes outside the workspace" rule.** `PLAN-001.md:420` forbids any step that
   writes outside the workspace "apart from Go's build and module caches". But `parity.rb` builds the Go binary
   into `<tmp>` and creates fresh temp project dirs (lines 310-319), and the Go tests use `t.TempDir()` and build
   the binary in `TestMain` (lines 280, 285). All of these write to the system temp directory. Ruby's
   `verify-planner` skill (`planner-ruby/.claude/skills/verify-planner/SKILL.md:8-9`) says such writes are
   blocked. Either allow the system temp directory explicitly, or point `TMPDIR` at a gitignored folder inside the
   workspace for the Verification run.

   **Applied:** The Verification rule now also allows writes to the system temp directory for the Go tests and `parity.rb`.

8. **`parity.rb` gets relative paths but runs each case in a temp directory.** Verification step 5
   (`PLAN-001.md:412`) passes `--ruby . --go ../planner-go`, and step 10 builds the Ruby command as
   `-I <ruby>/lib <ruby>/exe/planner` (line 311), run from a fresh temp project dir (line 317). With `--ruby .`,
   that resolves to `./lib` and `./exe/planner` inside the temp dir, and every Ruby case fails. Tell the script to
   `File.expand_path` both arguments before it changes directory.

   **Applied:** Step 10 now says `parity.rb` expands `--ruby` and `--go` with `File.expand_path` before it changes directory.

## Lower-confidence concerns

1. **`new` with `-d .` may not match Ruby.** `PLAN-001.md:267-268` says to join like `Pathname#/` "without cleaning
   `./`", and step 2 defines `Join` as `File.join`. `Pathname#+` skips `.` path components in the base
   (`new.rb:53`): I believe `Pathname('.') / 'x'` gives `x`, while `File.join('.', 'x')` gives `./x`. Then
   `planner new -d . A` would print `<stamp>-a/ITERATION-001.md` in Ruby and `./<stamp>-a/…` in Go. Add a parity
   case for `-d .` and `-d x/.`, and give `new` its own join that follows `Pathname#plus`.

   **Applied:** Step 8 now gives `new` its own join that follows `Pathname#plus`, with the expected outputs, and step 10 adds `-d .` and `-d x/.` parity cases.

2. **The "already exists" error in `new` contains an absolute path.** `new.rb:23-24` checks and reports
   `@context.root / folder`, so the message holds the absolute project path. The plan does not mention this. The
   Go port must use `Env.Root` there too. A parity case for it would differ between the two temp dirs unless the
   script also replaces each run's root with a placeholder.

3. **Ruby's `sort_by` is not stable.** `pull_request.rb:95` sorts threads with `sort_by`, which is unstable for
   equal `(path, line)` keys. The plan uses `sort.SliceStable` (`PLAN-001.md:206`). If a parity fixture has two
   open threads on the same path and line, the order may differ and Verification step 5 says never to change the
   expected behaviour. Keep keys unique in the fixtures, or note this as accepted.

   **Applied:** Step 5 now notes that tie order may differ and accepts it, and the step 10 feedback fixtures must give every open thread a distinct `(path, line)`.

4. **"Trimmed" and "strip" are not defined.** Ruby's `strip`/`rstrip` remove ASCII whitespace and NUL only
   (`gh.rb:16`, `pull_request.rb:87,142`, `review.rb:60`, `summarise.rb:61`, `install.rb:59`). Go's
   `strings.TrimSpace` also removes Unicode spaces such as U+00A0. Say which to use, for example an ASCII-only trim
   helper in `internal/plan` or a small shared package.

5. **`--only` with `StringSlice` differs at the edges.** pflag parses `StringSlice` values as CSV, so quotes are
   handled differently. `--only ""` gives an empty slice in Go. In Ruby it gives `[]`, which installs nothing
   (`install.rb:30,37-44`). If the Go code reads "no `--only`" as `len(only) == 0`, it installs every skill. Use
   `Flags().Changed("only")` to tell the two cases apart, or accept and document the difference.

6. **`File.file?` follows symlinks.** `latest_file.rb:14` and `iteration/next.rb:12` count symlinks to files.
   `os.ReadDir` entry types do not follow symlinks, so "only regular files" (`PLAN-001.md:161`) could be built with
   `DirEntry.Type().IsRegular()` and drop them. Say to use `os.Stat`.

7. **JSON escaping in `run --print`.** Go's encoder escapes U+2028 and U+2029, and Ruby's `JSON.pretty_generate`
   does not. A plan file containing either character would produce different `--print` output. This is rare.
   Accept it or note it.

8. **golangci-lint v2 will be noisy with this config.** v2 has no default exclusion presets. Without
   `linters.exclusions.presets` (for example `std-error-handling`, `common-false-positives`), errcheck will flag
   every unchecked `fmt.Fprintln(env.Stdout, …)` and revive's `exported` rule will flag every exported name without
   a doc comment (`PLAN-001.md:114-128`). This may be what you want, but `make` will not pass until it is handled.

9. **Ruby crashes in places where Go will print a `[planner]` message.** Ruby only rescues `Planner::Error`
   (`cli.rb:44`). Invalid JSON from `gh`, a missing `pullRequest` in the GraphQL response and filesystem errors
   crash with a backtrace. Go will print `[planner] …`. This is an improvement, but it is not listed under known
   deviations.

10. **Verification step 3 has no command.** `PLAN-001.md:408-409` asks for at least as many Go test cases as RSpec
    examples per package (301 `it` examples across 20 spec files), but does not say how to count them, for example
    by counting `=== RUN` lines from `go test -v` per package.

11. **Nothing checks the docs and copied files.** Verification diffs the skills catalog and the archive only. It
    does not check `LICENSE`, `.claude/skills/update-readme/SKILL.md` (both "copied unchanged"),
    `docs/archive/examples/plans`, or the TODO/GLOSSARY edits. A `diff` for each unchanged copy is cheap.

12. **"Fix the Go code" has no way out.** `PLAN-001.md:413-414` says never to change the Ruby code or the expected
    behaviour. A failure caused by a bug in `parity.rb` itself, or by Ruby non-determinism (concern 3), leaves no
    allowed fix. Allow fixing `parity.rb`, and allow stopping to ask when a difference looks deliberate.

## Top recommendations

1. Add `mkdir -p planner-go/docs/archive/examples` before the `examples/plans` copy in step 11.

   **Applied:** Step 11 now creates `planner-go/docs/archive/examples` before the copy.

2. Spell out the cobra wiring: `RunE`/`Args` on the root and on `skills` that return `UsageError`, a skills-specific
   `SetFlagErrorFunc`, and no `-v` shorthand (or list `-v` as a deviation).

   **Applied:** Step 8 now covers the root and `skills` `RunE`/`Args`, the skills flag-error function and a `--version` flag registered without a shorthand; step 9 adds tests for them.

3. Correct known deviation 1 and the ADR: Ruby's flag-taking commands already printed OptionParser help on `--help`.

   **Applied:** Known deviation 1 is reworded, and the ADR takes its wording from that list.

4. Make `parity.rb` expand `--ruby`/`--go` to absolute paths, and allow writes to the system temp directory (or set
   `TMPDIR` inside the workspace) in the Verification rules.

   **Applied:** Step 10 now expands both paths, and the Verification rule now allows writes to the system temp directory.

5. Record the `planner-ruby` `git status --short` baseline before step 1, and say whether to stage `REVIEW-*.md`
   in the commit.

   **Applied:** A new step 0 records the baseline, and the Commit section now stages `REVIEW-*.md` and `TABLE-OF-CONTENT.md`.

6. Add parity cases for `new -d .` and duplicate thread keys, or document them as accepted differences.

   **Applied:** Step 10 adds the `-d .` and `-d x/.` cases; the tie order for duplicate thread keys is accepted in step 5, and the fixtures avoid duplicate keys.
