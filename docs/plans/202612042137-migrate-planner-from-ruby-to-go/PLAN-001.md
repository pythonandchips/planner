# PLAN-001 — Rewrite planner in Go

Rewrite the `planner` CLI from `planner-ruby/` as idiomatic Go in `planner-go/`, a new git repository that will
later be pushed to `github.com/pythonandchips/planner`. The Go version must behave like the Ruby version: the same
commands, arguments, prompts (byte for byte), claude/gh argv, files written, stdout, stderr and exit codes. The only
differences are the ones listed under "Known deviations". The Ruby plan history moves to `docs/archive/`, an ADR
records why planner moved to Go, the README gets Go install steps, and a throwaway Ruby parity script proves that
the two versions match. `planner-ruby/` is left exactly as it is.

All paths in this plan are relative to the workspace root `/Users/colingemmell/dev/pythonandchips/planner/`, which
holds `planner-ruby/`, `planner-go/` and this plan folder `docs/plans/202612042137-migrate-planner-from-ruby-to-go/`.
The Ruby source in `planner-ruby/lib/planner/` is the specification. When this plan says "as Ruby", read that file
and reproduce its behaviour exactly.

## Decisions (resolved, do not revisit)

| Decision | Choice |
| --- | --- |
| Repo | New git repo in `planner-go/` (no Ruby git history). `planner-ruby/` stays untouched |
| GitHub remote / module path | `github.com/pythonandchips/planner`; main package at `cmd/planner` |
| Install method in README | `go install github.com/pythonandchips/planner/cmd/planner@latest`, plus clone and `go install ./cmd/planner` |
| CLI framework | `spf13/cobra` (built on pflag). TUI (e.g. Bubble Tea) is a separate concern, not added now |
| Usage/error output | Bad usage prints Ruby's exact USAGE text to stderr, exit 1; errors print `[planner] <msg>`, exit 1. Cobra extras kept: `--help`/`-h`, `help`, `completion`, `--version` |
| Help text | Cobra-generated help (stdout, exit 0) with one-line descriptions per command and flag descriptions taken from the README |
| Version | `0.2.0`; `planner --version` prints `planner version 0.2.0` |
| Hand-off to claude | Child process (`os/exec`), stdio passed through, SIGINT ignored by planner while claude runs, planner exits with claude's exit code |
| Usage stats capture | Not in this plan; add a TODO item |
| `claude` not on PATH | `[planner] claude is not installed; see https://docs.claude.com/en/docs/claude-code`, exit 1 (known deviation: Ruby crashes) |
| YAML | `gopkg.in/yaml.v3` |
| Tests | Port every RSpec example to Go tests using `stretchr/testify`, table-driven where several examples share a shape |
| Package layout | `cmd/planner` + `internal/` by domain: `cli`, `plan`, `prompt`, `agent`, `skills`, `feedback`, `gh` |
| Templates and skills | `embed.FS` + `text/template` (`.md.tmpl`); skills embedded; rendered prompts byte-identical to Ruby |
| Parity check | Port the specs, plus a throwaway parity script that runs both versions with fake `claude`/`gh` and diffs everything |
| Parity script | Written in Ruby, `parity.rb` in this plan folder, not wired into the Makefile or CI |
| Docs carried over | `planner-ruby/docs/plans/*` → `planner-go/docs/archive/*` (unchanged); `docs/TODO.md` and `docs/GLOSSARY.md` copied with Ruby paths/links updated; `docs/examples/plans` → `docs/archive/examples/plans`; this plan folder moves to `planner-go/docs/plans/` |
| Decision record | ADR `docs/decisions/0001-move-from-ruby-to-go.md` (Status, Date, Context, Decision, Consequences) |
| ADR reasons | Version management; single static binary; prototype phase over; future TUI; faster start-up |
| Tooling | Makefile + golangci-lint + GitHub Actions CI; no `mise.toml` |
| golangci-lint | Pinned with the go.mod `tool` directive, run as `go tool golangci-lint` |
| Lint config | `.golangci.yml` v2: default linters + revive, gocritic, misspell (no locale), errorlint; formatters gofmt, goimports |
| Repo-local `.claude/skills` | Copy `update-readme` unchanged; copy `verify-planner` adapted to Go (`make` is the check, nothing that writes outside the repo) |
| Shipped skills | All five unchanged, byte-identical |
| LICENSE | Copied unchanged |
| Flag edge cases | Accepted as known deviations: abbreviated long flags, unknown flags on flagless commands, `--help` everywhere |
| Manual check: real interactive hand-off | Leave out |
| Manual check: go install from GitHub | Leave out |
| Commit | Yes |

## Known deviations from Ruby

These are deliberate. The ADR's Consequences section lists them, and the parity script does not test them:

1. `--help`/`-h` on any command, `planner help [cmd]`, `planner completion <shell>` and `planner --version` print
   to stdout and exit 0. In Ruby, the top level, `plan`, `next`, `feedback` and `skills list` treated them as usage
   errors. The commands that take flags (`new`, `run`, `review`, `explore`, `summarise`, `toc`, `skills install`)
   already printed OptionParser's own help to stdout and exited 0 on `--help`, so for those only the help text
   changes.
2. Abbreviated long flags (`--mod opus`) are a usage error (Ruby's OptionParser accepted them).
3. Any argument that looks like a flag but isn't defined (for example `planner plan --x`) is a usage error: Ruby's
   USAGE on stderr, exit 1. Ruby gave a `[planner] …` message for `plan`, which has no flags.
4. `claude` missing from PATH prints the `[planner]` message above and exits 1 instead of crashing.

## Files to create / change

Everything under `planner-go/` is new:

```
planner-go/
├── .github/workflows/ci.yml
├── .claude/skills/update-readme/SKILL.md        (copied unchanged)
├── .claude/skills/verify-planner/SKILL.md       (adapted)
├── .gitignore
├── .golangci.yml
├── LICENSE                                       (copied unchanged)
├── Makefile
├── README.md                                     (from planner-ruby/README.md, updated)
├── go.mod, go.sum
├── cmd/planner/main.go
├── cmd/planner/main_test.go                      (port of spec/exe/planner_spec.rb)
├── internal/cli/        root.go, errors.go, new.go, next.go, plan.go, feedback.go, run.go, review.go,
│                        explore.go, summarise.go, toc.go, skills.go (+ *_test.go for each)
├── internal/plan/       latest.go, iteration.go, slug.go, names.go, paths.go, toc.go (+ tests)
├── internal/prompt/     prompt.go, templates/*.md.tmpl (+ tests)
├── internal/agent/      claude.go, spikes.go, exec.go (+ tests)
├── internal/skills/     catalog.go, install.go, catalog/<slug>/SKILL.md (5 skills, copied) (+ tests)
├── internal/feedback/   pullrequest.go (+ test)
├── internal/gh/         gh.go (+ test)
└── docs/
    ├── archive/<every folder from planner-ruby/docs/plans/>   (copied unchanged)
    ├── archive/examples/plans                                  (copied unchanged)
    ├── decisions/0001-move-from-ruby-to-go.md
    ├── GLOSSARY.md, TODO.md                                    (copied, updated)
    └── plans/202612042137-migrate-planner-from-ruby-to-go/     (this folder, moved here last)
```

New in this plan folder: `parity.rb`, which moves along with the folder.

## Implementation

Do the steps in order. Use `cp -R` for folder copies and plain `cp` for single files. Read each Ruby file before
porting it.

### 0. Record the planner-ruby baseline

From the workspace root, run `(cd planner-ruby && git status --short)` and note its output in the session (do not
write it into either repo). Verification step 7 compares against it.

### 1. Repository skeleton

- `cd planner-go && git init -b main`.
- `go mod init github.com/pythonandchips/planner`, then set the `go` directive to `go 1.27`.
- `go get github.com/spf13/cobra@latest gopkg.in/yaml.v3@latest github.com/stretchr/testify@latest`.
- `go get -tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`. This pins the resolved version in
  go.mod.
- Copy `planner-ruby/LICENSE` to `planner-go/LICENSE`.
- `.gitignore`:
  ```
  /planner
  /dist/
  /coverage.out
  .claude/worktrees/
  ```
- `.golangci.yml`:
  ```yaml
  version: "2"
  linters:
    enable:
      - revive
      - gocritic
      - misspell
      - errorlint
  formatters:
    enable:
      - gofmt
      - goimports
  ```
  Do not set a misspell locale: the code uses British spellings (`summarise`).
- `Makefile` (default target `check`; recipes indented with tabs):
  ```make
  .PHONY: check fmt vet lint test
  check: fmt vet lint test
  fmt:
  	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
  vet:
  	go vet ./...
  lint:
  	go tool golangci-lint run
  test:
  	go test ./...
  ```
- `.github/workflows/ci.yml`: name `ci`, on `push` and `pull_request`, one job on `ubuntu-latest`: checkout,
  `actions/setup-go` with `go-version-file: go.mod`, then `make`. Use the current major versions of
  `actions/checkout` and `actions/setup-go`.

### 2. `internal/plan`: plan folder domain logic (no I/O beyond the filesystem)

Port these, matching Ruby exactly:

- `paths.go`: `Join(dir, name string) string` and `Dir(path string) string`, which follow Ruby's `File.join` and
  `File.dirname`, **not** `filepath.Join`/`filepath.Dir`. Those clean paths (`./x/a` → `x/a`), but Ruby keeps them
  as typed, and prompts and stdout must keep paths as typed. `Join` removes trailing `/` from `dir` and joins with
  one `/`. `Dir` returns `.` when there is no `/`. Also add `TrimTrailingSlash` (Ruby `chomp('/')` removes exactly
  one trailing `/`). Use these helpers everywhere a path is shown or put into a prompt.
- `slug.go`: `Slug(name)`, as `Slug.call`: only ASCII `A-Z` is lowercased, every run of characters other than
  `[a-z0-9]` becomes `-`, then one leading and one trailing `-` are removed.
- `latest.go`: `Latest(path string, accepted *regexp.Regexp, kinds string) (string, error)`, as
  `LatestFile.resolve`, with the same error messages. Port the `NAME` regexp and the letters ordering (base name
  first, then by letter length, then alphabetically).
- `iteration.go`: `NextIteration(folder string) (string, error)`, as `Iteration::Next.path` (only regular files
  named `ITERATION-\d{3}\.md` count).
- `names.go`: `NextLetters(s string) string`, the Ruby `String#succ` sequence for lowercase letters (`a`…`z`,
  `aa`, `ab` …), and `FreeName(base string, taken func(string) bool) string`, which returns `base` or the first free
  `base-a`, `base-b` …. This is used for FINDINGS/REVIEW (`<base>.md` exists) and SUMMARY (a file `<base>` exists or
  `<base>.*` matches).
- `toc.go`: `const TOCFile = "TABLE-OF-CONTENT.md"` and `TOCPath(folder)`.

Ruby `format('%03d', number.to_i)` is `fmt.Sprintf("%03d", n)` after `strconv.Atoi`.

### 3. `internal/prompt`: embedded templates

- Convert every file in `planner-ruby/lib/planner/prompts/` to `internal/prompt/templates/<same name without
  .erb>.tmpl` (for example `plan.md.erb` → `plan.md.tmpl`, `_explore_stats.md.erb` → `_explore_stats.md.tmpl`). Also
  add `spike.md.tmpl` and `spike_on_branch.md.tmpl`, which hold the two heredoc prompts from
  `agents/claude_spikes.rb`, with the untrusted section as a field.
- `//go:embed templates/*.tmpl`; parse once with `template.New("").Option("missingkey=error")`.
- One exported typed function per prompt, each taking a data struct whose fields replace the ERB locals. For
  example `Plan(PlanData) (string, error)`, `Run(RunData)`, `Review(ReviewData)` (plan or findings template chosen by
  a field), `Explore(ExploreData)` (deep or not), `Summarise`, `TOC`, `TableOfContent(folder string, update bool)`,
  `Untrusted(sources []string, report string)` (with the `REPORT` default as an exported constant), `Spike(untrusted)`
  and `SpikeOnBranch(untrusted)`. As in Ruby, partials are rendered to strings first and passed in as fields
  (`TableOfContent`, `Untrusted`, the four `_explore_*` partials, whose locals are findings_file, model and title).
  Strip one trailing newline wherever Ruby calls `.chomp`.
- **Whitespace must match byte for byte.** Only `_table_of_content`, `_untrusted_content`, `review`,
  `review_findings` and `summarise` use ERB control tags (all with `trim_mode: '-'`, where `-%>` removes exactly one
  following newline). Go's `{{-`/`-}}` remove *all* adjacent whitespace, so check each conversion against the Ruby
  output. Where trimming would remove a blank line that ERB keeps, move the action onto the end of the previous line
  or drop the trim marker. The ERB templates contain no `{{`/`}}`, so no escaping is needed. The prompt tests (step
  9) and `parity.rb` are the check.

### 4. `internal/gh`

`Client` struct with a `Run func(name string, args ...string) (stdout, stderr []byte, err error)` field. The
default uses `exec.Command` with captured output. `JSON(v any, args ...string) error` runs `gh`. When `errors.Is(err,
exec.ErrNotFound)`, it returns the error `gh is not installed; see https://cli.github.com`. On a non-zero exit it
returns `gh failed: <stderr trimmed>`. Otherwise it unmarshals stdout into `v`.

### 5. `internal/feedback`

Port `Feedback::PullRequest` as typed structs for the `pr view` JSON and the GraphQL response (the GraphQL query
string is the same, byte for byte), with `Fetch(client, pr) (*PullRequest, error)`, `Empty() bool` and
`Markdown() string`. Match Ruby on these points:
- URL regexp and the error `gh returned an unexpected pull request URL: <url>`.
- The `too many` check and its message.
- Filtering (resolved/outdated threads, blank and `PENDING` comments, review states).
- Sort by `(path, line or 0)` with `sort.SliceStable`. Ruby's `sort_by` is not stable, so the order of threads with
  equal `(path, line)` keys may differ from Ruby; this is accepted.
- `ghost` for a null author; `line` is `*int`.
- `\r\n` → `\n`, the blockquote lines with trailing whitespace removed, and the section layout.

### 6. `internal/skills`

- Copy `planner-ruby/lib/planner/skills/*` to `internal/skills/catalog/` unchanged; `//go:embed all:catalog`.
- `catalog.go`: `type Skill struct{ Slug, Path, Description string }` and `All(fsys fs.FS) ([]Skill, error)`,
  sorted by slug, holding only folders that contain `SKILL.md`. Read the description from the frontmatter with the
  same regexp (`\A---\n(.*?)\n---\n`, dot matches newline). Use yaml.v3 into `map[string]any`; a parse error, a
  non-map result or a missing key gives `""`. Format the value as Ruby's `to_s` would for a string. `Catalog()`
  returns the embedded sub-FS.
- `install.go`: port `Skills::Install` (`--global` destination `$HOME/.claude/skills` shown as `~/.claude/skills`,
  otherwise `<cwd>/.claude/skills` shown as `.claude/skills`). Port these from Ruby: the `--only` handling (repeatable
  and comma-separated, unknown slugs give `Unknown skill: a, b`), the identical-tree check (same sorted list of
  relative files including dotfiles, same bytes), the confirm prompt (text, `[y/N] `, `y`/`yes`, otherwise
  `Install cancelled`) and the `unchanged …`/`installed … -> …` lines. Write files with mode 0644 and directories
  with 0755.

### 7. `internal/agent`

- `exec.go`: `func Exec(name string, args []string) (int, error)`, the default runner.
  - `exec.LookPath(name)`. When `errors.Is(err, exec.ErrNotFound)` it returns `ErrNotInstalled` (message above,
    without the `[planner] ` prefix, which the CLI adds).
  - Start the child with `os.Stdin/Stdout/Stderr`.
  - While the child runs, `signal.Notify` a channel for `os.Interrupt` and drain it, then `signal.Stop`.
  - Return the child's exit code (`128+signal` if it was killed by a signal).
- `claude.go`: `type Claude struct{ Exec func(name string, args []string) (int, error) }` and `New()`, which uses
  `Exec`. Methods `Plan`, `Run`, `Review`, `Explore`, `ExploreDeep`, `Summarise`, `TOC`, `RunTools()` and the
  `Default*Model()` methods. Each returns `(int, error)` and builds **exactly** the argv in `agents/claude.rb`,
  including every constant.
- `spikes.go`: the two spike agent definitions. **Key order in JSON matters**, so model `--agents` and `--settings`
  as structs whose field order follows the Ruby hashes (never `map`):
  - agents: `spike`, `spike_on_branch`; each has description, prompt, tools, model, maxTurns, then isolation (spike
    only).
  - settings: env, disableClaudeAiConnectors, worktree, permissions, sandbox{enabled, autoAllowBashIfSandboxed,
    allowUnsandboxedCommands, excludedCommands, network{allowedDomains}}.
  - Encode with `json.Encoder` and `SetEscapeHTML(false)`, then trim the trailing newline (Ruby `JSON.generate` does
    not escape `<>&`). `allowedDomains` must encode as `[]`, not `null`.

### 8. `internal/cli` and `cmd/planner`

- `errors.go`: `UsageError{Usage string}` (empty means the root USAGE) and `ExitError{Code int}`, the non-zero exit
  of the agent.
- `root.go`: `type Env struct{ Root, Home string; Stdin io.Reader; Stdout, Stderr io.Writer; Now func() time.Time;
  Agent Agent; Skills fs.FS; GH GHClient }`. This is the Ruby `Context`. Define the `Agent` interface here, where it
  is used, with the methods from step 7. `Execute(env Env, args []string) int`:
  - build the root `cobra.Command` (`Use: "planner"`, `Version: "0.2.0"`, `SilenceErrors`, `SilenceUsage`) and add
    the subcommands; keep cobra's default `help` and `completion` commands
  - register the version flag yourself with `root.Flags().Bool("version", false, …)` before executing, so cobra
    does not add a `-v` shorthand: `planner -v` stays a usage error, as in Ruby
  - `SetFlagErrorFunc` returns a `UsageError`
  - no args or an unknown command is a `UsageError`. Cobra's defaults do not do this (a root without `Run` prints
    help and exits 0, and an unknown command is a plain error), so give the root `Args: cobra.ArbitraryArgs` and a
    `RunE` that always returns `UsageError{}`. Subcommands are still matched first, so the root `RunE` only runs
    for no args or an unknown command
  - map errors: `UsageError` → print its usage (or root `USAGE`, byte-identical to `CLI::USAGE`) to stderr, return
    1; `ExitError` → return its code silently; any other error → `[planner] <msg>\n` to stderr, return 1. A
    successful agent hand-off returns claude's exit code (0)
  - set `Short` descriptions and flag usage strings from the README wording
- One file per command, porting `commands/*.rb`: the same argument checks (each check that raises `UsageError` in
  Ruby returns `UsageError` here), defaults from the agent, the same error messages, and `--lens -`/`--brief -`
  reading `Stdin`. Flags: `-m/--model` (run, review, explore, summarise, toc), `-p/--print` (run), `-l/--lens`
  (review), `-d/--deep` (explore), `-b/--brief` (summarise), `-d/--dir` (new), `--global` and `--only`
  (`StringSlice`, accumulates) (skills install). An empty `--model` is a usage error, as in Ruby.
  - `skills` has `list` and `install` subcommands. Any bad usage under `skills` prints the skills USAGE text. Give
    `skills` `Args: cobra.ArbitraryArgs` and a `RunE` that always returns `UsageError{Usage: SkillsUsage}` (so
    `planner skills` and `planner skills bogus` do not fall through to cobra's help), give it its own
    `SetFlagErrorFunc` returning `UsageError{Usage: SkillsUsage}`, and have every `UsageError` from `skills list`
    and `skills install` carry `SkillsUsage`.
  - `new` uses `Env.Now().Format("200601021504")`. It prints the folder joined like Ruby's `Pathname#/`: `dir`
    (default `docs/plans`) joined with `<stamp>-<slug>` and `ITERATION-001.md`. This is not `File.join`:
    `Pathname#plus` keeps a leading `./` before a name (`./x` → `./x/<stamp>-<slug>`) but skips `.` components of
    `dir` (expected: `.` → `<stamp>-<slug>`, `x/.` → `x/<stamp>-<slug>`). Give `new` its own join that follows
    `Pathname#plus`, and confirm the expected outputs with the `-d .` and `-d x/.` parity cases.
  - `run --print` writes `{prompt, model, allowedTools}` in that order. Use a `json.Encoder` with
    `SetIndent("", "  ")` and `SetEscapeHTML(false)`, so the output matches Ruby's `JSON.pretty_generate` plus
    `puts`.
  - The run prompt removes trailing newlines from the plan text (Ruby `sub(/\n+\z/, '')`).
  - `feedback` writes the file, prints its path, then runs the plan command's logic on it.
- `cmd/planner/main.go`: build `Env` from `os.Getwd()`, `os.UserHomeDir()`, os std streams, `time.Now`,
  `agent.New()`, `skills.Catalog()` and `gh.Client{}`, then `os.Exit(cli.Execute(env, os.Args[1:]))`.

### 9. Tests

Port every example in `planner-ruby/spec/` to the Go package that owns the code, using testify (`require` for
setup, `assert` for checks) and `t.TempDir()` + `t.Chdir()` in place of Ruby's temp directory setup. Map them like
this:

| Ruby spec | Go test |
| --- | --- |
| `spec/exe/planner_spec.rb` | `cmd/planner/main_test.go` (build the binary once in `TestMain`, run it with `os/exec`) |
| `spec/planner/cli_spec.rb` | `internal/cli/root_test.go` |
| `spec/planner/commands/<name>_spec.rb` | `internal/cli/<name>_test.go` |
| `spec/planner/latest_file_spec.rb`, `slug_spec.rb`, `table_of_content_spec.rb` (path part) | `internal/plan/*_test.go` |
| `spec/planner/untrusted_content_spec.rb`, `table_of_content_spec.rb` (section part) | `internal/prompt/*_test.go` |
| `spec/planner/skill_catalog_spec.rb` | `internal/skills/catalog_test.go` |
| `spec/planner/agents/claude_spec.rb` | `internal/agent/claude_test.go` (fake `Exec` records argv) |
| `spec/planner/tools/gh_spec.rb` | `internal/gh/gh_test.go` |
| `spec/planner/feedback/pull_request_spec.rb` | `internal/feedback/pullrequest_test.go` |

Each Ruby example has a Go test or table case that checks the same expected values, with the same literal strings.
Add tests for the Go-only behaviour:
- `NextLetters` (`z` → `aa`, `az` → `ba`) and `Join`/`Dir` with `./` and trailing-slash inputs.
- `agent.Exec`: run a helper test binary (the `os.Args[0]` + env var re-exec pattern) that exits 3, and assert that
  3 is returned; a missing binary returns `ErrNotInstalled`.
- `Execute` returns the agent's exit code and prints nothing for `ExitError`; `claude is not installed` gets the
  `[planner] ` prefix.
- `--version` prints `planner version 0.2.0`, `-v` prints the root USAGE to stderr and returns 1, and `--help`
  exits 0 with output on stdout.
- `planner skills` with no subcommand and `planner skills install --bogus` print the skills USAGE and return 1.
- JSON key order and `[]` for `allowedDomains` in the explore-deep argv.

### 10. Parity script: `docs/plans/202612042137-migrate-planner-from-ruby-to-go/parity.rb`

A standalone Ruby script that uses only the stdlib: `ruby parity.rb --ruby <planner-ruby dir> --go <planner-go dir>`.
It expands both `--ruby` and `--go` with `File.expand_path` before it changes directory. It:

1. Builds the Go binary with `go build -o <tmp>/planner-go ./cmd/planner` (run in the `--go` dir). The Ruby
   command is `[RbConfig.ruby, "-I", "<ruby>/lib", "<ruby>/exe/planner"]`.
2. Writes a fake bin dir with two executable scripts (`#!` pointing at `RbConfig.ruby`). Both append
   `JSON.generate(ARGV)` as one line to `$PARITY_LOG`:
   - `claude` exits with `$FAKE_CLAUDE_EXIT` (default 0).
   - `gh` prints the canned JSON for the case's `pr view` / `api graphql` call, or prints `$FAKE_GH_STDERR` to stderr
     and exits 1 when that variable is set.
3. For each case, runs both implementations, each in its own fresh temp project dir built by the case's setup
   (fixture files). Each run gets `HOME=<that dir>/home`, `PATH=<fakebin>:$PATH`, the case's stdin and the case's
   env. It captures stdout, stderr, the exit status, the `PARITY_LOG` lines, and a snapshot of every file under the
   project dir and HOME (relative path + content).
4. Normalises `\d{12}` timestamps to `<STAMP>`, compares the two results, and for a mismatch prints `FAIL <case>`
   with a `diff -u` of the two results. Otherwise it prints `ok <case>`. It exits 1 if any case failed.

Cases (each with the relevant fixture files):
- top level: no args; unknown command; `-v`.
- `new`: `"Hello World"`; `--dir work/plans "Add login"`; `-d ./x "A"`; `-d . "A"`; `-d x/. "A"`; `"!!!"`; no name.
- `next`: folder; folder with trailing `/`; missing folder; two args.
- `plan`: an iteration file; a folder with `ITERATION-001.md` and `ITERATION-002.md`; a missing file; a `PLAN-001.md`
  path; a folder with no iteration; claude exiting 3.
- `run`: a file; a folder; `-m opus`; `--model=haiku`; `--print`; `-p` on a folder; an `ITERATION` file; `--model ""`.
- `review`: a PLAN file; `FINDINGS-001-a.md`; a folder where `REVIEW-001.md` exists; `--lens security`; `--lens -`
  with stdin; `-l "  "`; a folder whose latest number has both PLAN and FINDINGS files.
- `explore`: an iteration file; `--deep`; `-d -m sonnet`; existing `FINDINGS-001.md` and `FINDINGS-001-a.md`; a folder
  name without a timestamp prefix.
- `summarise`: a PLAN file; `--brief "a diagram"`; `--brief -` with stdin; existing `SUMMARY-001.md` and a
  `SUMMARY-001-a/` folder.
- `toc`: a folder; `-m sonnet`; a missing folder.
- `skills`: no subcommand; `bogus`; `list`; `install`; `install --global`; `install --only commit-message,writing-erb`;
  `--only commit-message --only writing-todos`; `--only nope`; install into an up-to-date dir; install over a
  changed skill with stdin `y\n`, then `n\n`, then empty.
- `feedback`: a PR with inline threads (a resolved one, an outdated one, a pending comment, a null line, a null
  author), reviews and conversation comments; a PR with no comments; gh failing; a `hasNextPage: true` list; a
  bad URL. Give every open inline thread in the fixtures a distinct `(path, line)`, because Ruby's `sort_by` is not
  stable (step 5).

Leave out the known deviations.

### 11. Docs

- `mkdir -p planner-go/docs/archive/examples`, then `cp -R planner-ruby/docs/plans/. planner-go/docs/archive/` and
  `cp planner-ruby/docs/examples/plans planner-go/docs/archive/examples/plans` (a single file, the old bash `plans`
  script). Do not change archived files.
- Copy `docs/GLOSSARY.md` and `docs/TODO.md`, then update them:
  - GLOSSARY "skill": the folder is `internal/skills/catalog/<slug>/`.
  - TODO: change the link `plans/202611181357-run-latest-file/PLAN-001.md` to `archive/…`.
  - TODO: remove the `--help`/`-h` item and the "Keep organising `lib/planner` into domain boundaries" item (this
    plan does both).
  - TODO: add `- Record usage stats (exit code, elapsed time, tokens from the claude session transcript via
    --session-id) after the claude child process exits. From [PLAN-001.md](plans/202612042137-migrate-planner-from-ruby-to-go/PLAN-001.md).`
  - Change any other `lib/planner/...` path to its Go location. Leave every other line as it is.
- `docs/decisions/0001-move-from-ruby-to-go.md`: title `# 0001 — Move planner from Ruby to Go`, then
  `Status: Accepted` and `Date: 2026-12-04`, then these sections:
  - **Context**: Ruby was chosen for fast prototyping; installing needs a matching Ruby + bundler + gem install, and
    version management across projects and toolchains was the pain.
  - **Decision**: rewrite in Go as one static binary, module `github.com/pythonandchips/planner`, installed with
    `go install`; same behaviour; Ruby plan history kept in `docs/archive/`.
  - **Consequences**: good (no runtime to manage; single static binary; faster start-up; the command set has
    settled now the prototype phase is over; Go TUI libraries such as Bubble Tea for planned interactive features;
    a child-process hand-off leaves room to record usage stats later). Costs (a rewrite; more verbose code; the
    Ruby-specific skills planner ships are no longer used to build planner itself). Then the four known deviations.
- `README.md`: copy `planner-ruby/README.md` and edit it with the `update-readme` skill rules:
  - Install section:
    ````markdown
    Needs Go 1.27 or later.

    ```sh
    go install github.com/pythonandchips/planner/cmd/planner@latest
    ```

    Or from a clone:

    ```sh
    git clone https://github.com/pythonandchips/planner.git
    cd planner
    go install ./cmd/planner
    ```
    ````
  - Under Usage, add one line: `` `planner --help` (or `planner <command> --help`) shows help, `planner --version` the version, and `planner completion <shell>` prints a shell completion script. ``
  - Development: `make  # gofmt check, go vet, golangci-lint, tests`.
  - Contributing: replace `bundle exec rake` with `make`, and add `` Plan folders from the Ruby version are in `docs/archive/`. ``
- `.claude/skills/update-readme/SKILL.md`: copy unchanged.
- `.claude/skills/verify-planner/SKILL.md`: copy it and reword it for Go. It says the agent cannot write outside
  the repo; a Verification step must never run `go install` (or anything else that writes outside the repo apart
  from Go's own build and module caches); `make` is the check. When reviewing a plan, flag such steps and suggest
  `make`. Update the frontmatter description to match.

### 12. Move this plan folder (last implementation step)

After Verification passes, `mkdir -p planner-go/docs/plans` and
`mv docs/plans/202612042137-migrate-planner-from-ruby-to-go planner-go/docs/plans/`, then remove the now-empty
workspace-root `docs/plans` and `docs` directories. Append the run's deviations and stats to the moved
`planner-go/docs/plans/202612042137-migrate-planner-from-ruby-to-go/PLAN-001.md`.

## Verification

Run from `planner-go/` unless stated otherwise:

1. `go mod tidy` runs cleanly (keep whatever it writes to `go.mod`/`go.sum`).
2. `make` passes: gofmt check, `go vet ./...`, `go tool golangci-lint run`, `go test ./...`.
3. `go test ./...` runs a test for every Ruby example: in each test package, the number of test cases is at least
   the number of `it` examples in the matching spec file(s) listed in step 9.
4. `go run ./cmd/planner --version` prints `planner version 0.2.0`.
5. Parity: from the workspace root, run
   `(cd planner-ruby && mise exec -- ruby ../docs/plans/202612042137-migrate-planner-from-ruby-to-go/parity.rb --ruby . --go ../planner-go)`.
   Every case prints `ok` and it exits 0. If a case fails, fix the Go code (never the Ruby code or the expected
   behaviour) and run it again.
6. `diff -r planner-ruby/lib/planner/skills planner-go/internal/skills/catalog` and
   `diff -r planner-ruby/docs/plans planner-go/docs/archive --exclude=examples` print nothing (run from the
   workspace root).
7. `cd planner-ruby && git status --short` shows the same output as recorded in step 0 (planner-ruby untouched).

Do not add `go install` or any step that writes outside the workspace, apart from Go's build and module caches and
the system temp directory (the Go tests' `t.TempDir()` and `TestMain` binary, and `parity.rb`'s binary and temp
project dirs).

## Commit

Commit only after the change has been implemented, every Verification step passes, and step 12 has moved the plan
folder. Never commit before. Do not push.

In `planner-go/` (initialised in step 1), stage everything listed under "Files to create / change" by path. This
includes every file in `docs/plans/202612042137-migrate-planner-from-ruby-to-go/`: `ITERATION-001.md`,
`PLAN-001.md`, `parity.rb`, and any `REVIEW-*.md` and `TABLE-OF-CONTENT.md` written by reviews. Check
`git status --short` first: it must show no built binary, coverage file or other untracked file outside that list.

Suggested commit message (write it with the `commit-message` skill):

```
Rewrite planner in Go

planner was written in Ruby to prototype quickly, but every install
needs a matching Ruby, bundler and gem setup, and keeping those
versions in step across projects has become the main cost. Go builds
one static binary that installs with go install.

The Go version keeps every command, flag, prompt and file the Ruby
version had, checked against it by a parity script. It uses cobra,
which adds --help, help, completion and --version. Prompts and skills
are embedded in the binary, and claude now runs as a child process
so usage stats can be recorded later.

The Ruby plan history moves to docs/archive, and
docs/decisions/0001-move-from-ruby-to-go.md records why.

Assisted-by: Claude Code (Claude Opus 5.5, plan)
Assisted-by: Claude Code (Claude Opus 5.5, review)
```

## Deviations

- Parity case `feedback full PR` failed because Ruby's `exec` replaces the process without flushing `$stdout`, so
  when stdout is a pipe the Ruby version loses the ITERATION path it printed before handing off to claude (on a
  terminal it is flushed, and the RSpec example expects it); changed
  `docs/plans/202612042137-migrate-planner-from-ruby-to-go/parity.rb` to preload a temp file setting
  `$stdout.sync = true` with `-r` in the Ruby command, so the Ruby run prints as it does on a terminal

---

## Stats

| Field | Value |
| --- | --- |
| Status | Completed |
| Started | 2026-12-04T22:24:33Z |
| Finished | 2026-12-04T22:41:18Z |
| Elapsed | 16m 45s |
| Model | opus |
| Tokens | ~230k (estimate) |

### Commands that needed help

| Command | What happened | Suggested fix |
| --- | --- | --- |
| `cat -A <files>` | Failed with `cat: illegal option -- A` (BSD cat on macOS); rerun with plain `cat` | Use `cat -e` (or `cat -vet`) on macOS to show line endings |
