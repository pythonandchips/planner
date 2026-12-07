# PLAN-001 — Capture real usage stats from the claude session

Planner already runs claude as a child process. It will pass a session ID it generates (`--session-id <uuid>`),
time the session, and after claude exits read the session transcript's `cost-state` line from
`~/.claude/projects/*/<uuid>.jsonl`. It then writes a measured `### Usage` table (times, models, tokens, cost,
exit code) itself, instead of the LLM estimating them. `plan` appends a `## Stats` block with
`| Status | Completed |` plus the usage to the `ITERATION-<N>.md`. `run`, `explore` (and `--deep`) and `review`
append the usage to the file they produced. `summarise` and `toc` print it to stderr. The prompts stop asking the
LLM for times, model and tokens, but the LLM still writes the Status, Stopped at, Reason and "Commands that needed
help" parts that only it knows.

## Decisions (resolved, do not revisit)

| Decision | Choice |
| --- | --- |
| Where the token numbers come from | The last `cost-state` line of the session transcript `<Home>/.claude/projects/*/<session-id>.jsonl`, found by glob (read-only, outside the repo). Planner passes `--session-id <uuid>` to claude |
| Fields planner writes | Started, Finished, Elapsed, Model, Input tokens, Output tokens, Cache read tokens, Cache write tokens, Cost, Exit code |
| Model value | The model IDs from cost-state's `modelUsage`, sorted and comma separated (e.g. `claude-haiku-5-5, claude-opus-5-5`) |
| Number formats | Times in UTC as `2026-12-07T19:35:06Z`; Elapsed as `17m 29s`; tokens with thousands separators (`506,842`); Cost as `$0.35` |
| LLM-only stats | The LLM keeps writing Status, Stopped at and Reason (run) and "Commands that needed help" (run, explore, summarise). Started/Finished/Elapsed/Model/Tokens come out of every prompt |
| Commands and files | plan → `ITERATION-<N>.md`; run → `PLAN-<N>.md`; explore and explore `--deep` → the `FINDINGS-<N>.md` file; review → the `REVIEW-<N>.md` file |
| summarise and toc | Print the same usage table to stderr after claude exits. The summarise prompt drops its Model/Tokens stats table but keeps "Commands that needed help" |
| When to append | Whenever the target file exists after claude exits, whatever the exit code. Skip silently when the file does not exist. No stats when the hand-off itself errors (e.g. claude not installed) |
| Layout | Planner appends `### Usage` and its table at the very end of the file. If the file has no `## Stats` line, planner first writes `---` and `## Stats`. For plan, it also writes a `\| Field \| Value \|` table with `\| Status \| Completed \|` under that heading |
| Explore prompt stats | The LLM adds `---`, `## Stats` and `### Commands that needed help` only when there were commands that needed help, and adds nothing otherwise |
| Missing transcript or cost-state | Still write the table, with Model, the four token rows and Cost set to `unknown`, and print `[planner] no usage found for session <id>` to stderr. The command's exit code is unchanged |
| Code split | The CLI owns stats. Each `Agent` method takes a `sessionID`, and `agent.Claude` passes `--session-id`. The CLI generates the UUID, times the hand-off with `env.Now`, and uses a new `internal/stats` package to read the transcript and render the table |
| `planner run --print` | Unchanged; no stats |
| Unused `Model` prompt field | Removed from `prompt.RunData`, `ExploreData` and `SummariseData` and their callers |
| Committing appended stats | Planner changes no git state. Stats appended after claude exits stay in the working tree. No prompt change for staging |
| Docs | Update `README.md` with the `update-readme` skill. Delete three `docs/TODO.md` items (listed below) |
| DECISIONS.md rows | None kept: every decision here is recorded in the code, prompts and README once the plan runs |
| Commit | Yes |
| Commit staging | Also stage `ITERATION-001.md` and `DECISIONS.md` from the plan folder |

## Files to create / change

- `internal/stats/stats.go` — new: session ID, transcript reading, table rendering
- `internal/stats/stats_test.go` — new
- `internal/agent/claude.go`, `internal/agent/claude_test.go` — `sessionID` parameter and `--session-id` flag
- `internal/cli/root.go` — `Agent` interface gains `sessionID` parameters
- `internal/cli/stats.go` — new: `handOffWithStats`
- `internal/cli/plan.go`, `run.go`, `review.go`, `explore.go`, `summarise.go`, `toc.go` — use it
- `internal/cli/root_test.go` — fake agent records session IDs and can write a fake transcript
- `internal/cli/stats_test.go` — new
- `internal/cli/run_test.go`, `explore_test.go`, `summarise_test.go` — update prompt assertions
- `internal/prompt/prompt.go` — remove `Model` fields
- `internal/prompt/templates/run.md.tmpl`, `_explore_stats.md.tmpl`, `summarise.md.tmpl` — drop the measured rows
- `README.md`, `docs/TODO.md`

## Implementation

### 1. `internal/stats/stats.go` (new package `stats`)

Package comment: `// Package stats reads a claude session's usage from its transcript and renders it as a markdown table.`

```go
// Usage is a session's totals from the transcript's cost-state line.
type Usage struct {
	Models                                                  []string
	InputTokens, OutputTokens, CacheReadTokens, CacheWriteTokens int64
	CostUSD                                                 float64
}
```

- `func NewSessionID() (string, error)`: 16 bytes from `crypto/rand`; set `b[6] = b[6]&0x0f | 0x40` and
  `b[8] = b[8]&0x3f | 0x80`; return `fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])`.
- `func Find(home, sessionID string) (Usage, bool)`: `filepath.Glob(filepath.Join(home, ".claude", "projects", "*",
  sessionID+".jsonl"))`; return false when there is no match or a read fails. Read the first match, split on `\n`,
  and `json.Unmarshal` each non-empty line into:

  ```go
  struct {
  	Type         string  `json:"type"`
  	TotalCostUSD float64 `json:"totalCostUSD"`
  	ModelUsage   map[string]struct {
  		InputTokens              int64 `json:"inputTokens"`
  		OutputTokens             int64 `json:"outputTokens"`
  		CacheReadInputTokens     int64 `json:"cacheReadInputTokens"`
  		CacheCreationInputTokens int64 `json:"cacheCreationInputTokens"`
  	} `json:"modelUsage"`
  }
  ```

  Skip lines that fail to parse. Keep the last line whose `Type` is `"cost-state"`; return false when there is
  none. Models are the sorted `ModelUsage` keys, the four token fields are summed across models, and `CostUSD` is
  `TotalCostUSD`.
- `func Table(started, finished time.Time, usage Usage, found bool, exitCode int) string` returns, ending in `\n`:

  ```
  | Field | Value |
  | --- | --- |
  | Started | 2026-12-07T19:35:06Z |
  | Finished | 2026-12-07T19:52:35Z |
  | Elapsed | 17m 29s |
  | Model | claude-haiku-5-5, claude-sonnet-5-5 |
  | Input tokens | 7,620 |
  | Output tokens | 5,405 |
  | Cache read tokens | 506,842 |
  | Cache write tokens | 61,769 |
  | Cost | $0.35 |
  | Exit code | 0 |
  ```

  Times are `t.UTC().Format(time.RFC3339)`. Elapsed is `finished.Sub(started)` truncated to seconds and written as
  `fmt.Sprintf("%dm %ds", minutes, seconds)` with minutes = total whole minutes. Tokens use a small helper that
  inserts commas every three digits. Cost is `fmt.Sprintf("$%.2f", usage.CostUSD)`. When `found` is false, Model,
  the four token rows and Cost are `unknown`.

### 2. `internal/agent/claude.go`

Add a trailing `sessionID string` parameter to `Plan`, `Run`, `Review`, `Explore`, `ExploreDeep`, `Summarise` and
`TOC`. Each passes `"--session-id", sessionID` straight after its `"--model", <model>` pair; nothing else in the
argv changes. Update the doc comments if needed. In `claude_test.go`, pass a session ID such as `"sid"` and add
`"--session-id", "sid"` after the model in every expected argv.

### 3. `internal/cli/root.go`

Add the same trailing `sessionID string` parameter to the seven hand-off methods of the `Agent` interface.

### 4. `internal/cli/stats.go` (new)

```go
var statsHeading = regexp.MustCompile(`(?m)^## Stats$`)

// handOffWithStats hands off to the agent under a new session ID and times it. It then appends the session's
// usage to file, under a "## Stats" heading it adds when missing (with status in a table under it when status
// is not ""), or prints the usage to stderr when file is "". It skips a file that does not exist.
func handOffWithStats(env Env, file, status string, start func(sessionID string) (int, error)) error
```

1. `id, err := stats.NewSessionID()`; return err on failure.
2. `started := env.Now()`, `code, err := start(id)`, `finished := env.Now()`. If err is not nil, return it.
3. `usage, found := stats.Find(env.Home, id)`. If not found, write `[planner] no usage found for session <id>\n`
   to `env.Stderr`.
4. `table := stats.Table(started, finished, usage, found, code)`.
5. If file is `""`, write `"\n### Usage\n\n" + table` to `env.Stderr`.
6. Otherwise, if `isFile(file)`, read it and build the text to append:
   - `"\n"` first if the content is non-empty and does not end in `\n`;
   - then, if `statsHeading` does not match the content: `"\n---\n\n## Stats\n"`, and when status is not `""`,
     `"\n| Field | Value |\n| --- | --- |\n| Status | " + status + " |\n"`;
   - then `"\n### Usage\n\n" + table`.

   Append it with `os.OpenFile(file, os.O_APPEND|os.O_WRONLY, 0)`; return any error.
7. `return handOff(code, nil)`.

For an ITERATION file `brief\n`, the result is:

```
brief

---

## Stats

| Field | Value |
| --- | --- |
| Status | Completed |

### Usage

| Field | Value |
...
```

### 5. Commands

Replace each `handOff(env.Agent.X(...))` with `handOffWithStats`:

- `plan.go`: `handOffWithStats(env, file, "Completed", func(id string) (int, error) { return env.Agent.Plan(text, id) })`
  where `file` is the iteration file.
- `run.go`: file is the plan file, status `""`. Remove the `model` parameter from `runPrompt` and `Model: model`
  from the `RunData` literal. `--print` is unchanged.
- `review.go`: file is `reviewFile`, status `""`.
- `explore.go`: file is `findingsFile`, status `""`, for both `Explore` and `ExploreDeep`. Remove `Model: model`
  from the `ExploreData` literal.
- `summarise.go`: file `""`. Remove `Model: model` from the `SummariseData` literal.
- `toc.go`: file `""`.

### 6. `internal/prompt/prompt.go`

Remove `Model` from `RunData`, `ExploreData` and `SummariseData`. In `Explore`, the partials' locals become
`struct{ FindingsFile, Title string }{data.FindingsFile, data.Title}`, and the `ExploreData` doc comment says
`FindingsFile and Title also fill the explore partials.`

### 7. Templates

`run.md.tmpl`:
- Delete the two lines ``Before anything else, run `date -u +%Y-%m-%dT%H:%M:%SZ` `` / `and keep the output as the
  start time.` and the blank line after them.
- In `## Stats`, replace ``To write the stats, run `date -u +%Y-%m-%dT%H:%M:%SZ` `` / `for the finish time. Then
  add the following to the very` with `To write the stats, add the following to the very`, re-wrapping the
  paragraph to the template's line width.
- In the stats block, delete the `Started`, `Finished`, `Elapsed`, `Model` and `Tokens` rows, keeping `Status`,
  `Stopped at` and `Reason`.

`_explore_stats.md.tmpl`: keep the first paragraph (the list of commands) and
`Add the stats only once, when the user tells you to` / `finish.`. Replace the rest with:

````
When there were commands that needed help, add the
following to the very end of `{{.FindingsFile}}`,
below everything already there, and change nothing
else in that file. When there were none, add nothing.

```
---

## Stats

### Commands that needed help

| Command | What happened | Suggested fix |
| --- | --- | --- |
| `<command>` | <what happened> | <the permission or instruction that would let it run unassisted> |
```
````

`summarise.md.tmpl`:
- Replace `Never add stats to the output. Give them only in the` / `reply, as shown under "Summary for the user".`
  with `Never add the commands that needed help to the` / `output. Give them only in the reply, as shown under` /
  `"Summary for the user".`
- In both reply formats, delete the `**Stats:**` label, its table and the blank line after it, so
  `**Commands that needed help:**` follows the line before directly after one blank line.

### 8. Tests

`internal/cli/root_test.go`:
- `fakeAgent` gains `sessionIDs []string`, `home string` and `transcript string`. Each method takes the
  `sessionID` parameter, appends it to `sessionIDs`, and when `transcript` is non-empty writes it to
  `<home>/.claude/projects/-repo/<sessionID>.jsonl` before returning. Leave the `call` struct unchanged.
- `newHarness` sets `agent.home` to the harness `Home`.
- Fix any existing assertion that now fails because hand-offs print the warning or a stderr table, by narrowing
  it to what it checks rather than removing the check.

`internal/cli/stats_test.go` (new), using a transcript with one `cost-state` line for two models:
- plan appends `---`, `## Stats`, the `| Status | Completed |` table and `### Usage` with the real numbers to the
  ITERATION file;
- run appends only `### Usage` when the plan already has a `## Stats` line, and adds `---`/`## Stats` (with no
  Status table) when it has none;
- review appends to the REVIEW file and explore appends to the FINDINGS file;
- explore with no FINDINGS file written appends nothing and does not create the file;
- a non-zero agent exit code still appends, records `| Exit code | 3 |`, and planner exits 3;
- summarise and toc print `### Usage` and the table to stderr;
- with no transcript, the table has `| Model | unknown |` and stderr has `[planner] no usage found for session `;
- the session ID handed to the agent is a v4 UUID and is the one in the transcript path.

`internal/stats/stats_test.go` (new): `NewSessionID` matches
`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`; `Find` uses the last `cost-state` line,
sums tokens across models, sorts the models, skips unparseable lines, and returns false with no file or no
cost-state line; `Table` formats times, elapsed, commas, cost and the `unknown` rows. Work out the expected values
from the test input rather than copying them from this plan.

Prompt tests:
- `run_test.go`: delete the "asks for the start time before anything else", "fills in the model and asks for a
  labelled token estimate" and "puts the chosen model in the stats" cases and the `| Model | x |` assertion in
  "prints the chosen model". Add a case that the prompt excludes `date -u`, `| Started |`, `| Model |` and
  `| Tokens |`, and still includes `| Status | Completed or Stopped |`.
- `explore_test.go`: in "has the stats with the model" (rename it "has the commands that needed help in the
  stats"), expect `"---\n\n## Stats\n\n### Commands that needed help"` and `When there were none, add nothing.`, and
  exclude `| Model |` and `| Tokens |`. In the deep "shares the findings, check-in, stats …" test, replace
  `| Model | default-explore-model |` with `### Commands that needed help`.
- `summarise_test.go`: in "has both reply formats with the model in the stats" (rename it "has both reply formats
  with the commands that needed help"), drop `"<the summary>\n\n**Stats:**"` and the model row. Expect
  `"<the summary>\n\n**Commands that needed help:**"` and `Never add the commands that needed help to the`, and
  exclude `**Stats:**` and `| Tokens |`.

### 9. Docs

`README.md` (follow the `update-readme` skill, keep edits small):
- `planner plan`: add that after the session planner appends a `## Stats` block with `Status: Completed` and the
  session's measured usage to the `ITERATION-<N>.md`.
- `planner run`: change "then append deviations and stats to the plan" to say the agent appends deviations and its
  status, and planner then appends the measured usage.
- `planner review` and `planner explore`: one sentence each that planner appends the measured usage to the
  REVIEW/FINDINGS file.
- `planner summarise` and `planner toc`: one sentence each that planner prints the measured usage to stderr.
- Say once (in the `planner plan` text or a short note under `## Usage`) what the usage is: start, finish and
  elapsed time, models, tokens, cost and exit code, read from the claude session transcript under
  `~/.claude/projects`.

`docs/TODO.md` (follow the `writing-todos` skill): delete these three items:
- `- Ensure all files output a estimate token usage`
- `- Record usage stats (exit code, elapsed time, tokens from the claude session transcript via --session-id) after the claude child process exits. From [PLAN-001.md](plans/202612042137-migrate-planner-from-ruby-to-go/PLAN-001.md).`
- `- Record real token usage and elapsed time in the stats instead of the agent's estimate, …` (the Advised TODO
  item starting with these words)

## Verification

1. `gofmt -w` the changed Go files, then run `make`. It must pass (fmt, vet, lint, test).
2. `go test ./internal/stats/... ./internal/cli/... ./internal/agent/...` passes, and the new tests listed under
   step 8 are present.

## Commit

Commit only after the change has been implemented and every Verification step passes, never before.

Stage:
- `internal/stats/stats.go`, `internal/stats/stats_test.go`
- `internal/agent/claude.go`, `internal/agent/claude_test.go`
- `internal/cli/root.go`, `internal/cli/stats.go`, `internal/cli/plan.go`, `internal/cli/run.go`,
  `internal/cli/review.go`, `internal/cli/explore.go`, `internal/cli/summarise.go`, `internal/cli/toc.go`
- `internal/cli/root_test.go`, `internal/cli/stats_test.go`, `internal/cli/run_test.go`,
  `internal/cli/explore_test.go`, `internal/cli/summarise_test.go`, and any other test file changed under step 8
- `internal/prompt/prompt.go`, `internal/prompt/templates/run.md.tmpl`,
  `internal/prompt/templates/_explore_stats.md.tmpl`, `internal/prompt/templates/summarise.md.tmpl`
- `README.md`, `docs/TODO.md`
- `docs/plans/202612072005-capture-command-stats/ITERATION-001.md`,
  `docs/plans/202612072005-capture-command-stats/PLAN-001.md`,
  `docs/plans/202612072005-capture-command-stats/DECISIONS.md`,
  `docs/plans/202612072005-capture-command-stats/TABLE-OF-CONTENT.md`

Suggested commit message:

```
Record measured usage stats from the claude session

The stats in plans and findings were the agent's own guesses: token
counts were estimates and some elapsed times were too short to be
true.

- Planner starts claude with its own --session-id, times the
  session, and reads totals from the transcript's cost-state line.
- plan, run, explore and review append a Usage table (times, models,
  tokens, cost, exit code) to the file they produced. plan also marks
  the iteration Completed. summarise and toc print the table.
- The prompts no longer ask for times, model or token estimates.

Assisted-by: Claude Code (Claude Opus 5.5, plan)
```

## Deviations

- The run prompt test "appends the stats to the plan file" failed because step 7 re-wraps the stats paragraph;
  changed `internal/cli/run_test.go` to expect ``of `PLAN-001.md`, below everything already there,``
- The explore prompt test "has the commands that needed help in the stats" failed on its old
  `Add the following to the very end of` line, which step 7 replaces; changed `internal/cli/explore_test.go` to
  expect ``following to the very end of `docs/plans/x/FINDINGS-001.md`,`` instead
- The deep explore argv tests failed because `--session-id <id>` shifts the later arguments by two; changed
  `internal/agent/claude_test.go` to index the shifted positions

---

## Stats

| Field | Value |
| --- | --- |
| Status | Completed |
| Started | 2026-12-07T22:38:42Z |
| Finished | 2026-12-07T22:41:09Z |
| Elapsed | 2m 27s |
| Model | sonnet |
| Tokens | ~120k (estimate) |
