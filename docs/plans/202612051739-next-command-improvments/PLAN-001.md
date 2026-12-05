# PLAN-001 — Start an iteration from a GitHub issue with `planner next`

`planner next <plan-folder>` creates an empty `ITERATION-<NNN>.md`. Add an optional second argument, a GitHub
issue, so `planner next <plan-folder> <issue>` fetches the issue's number, title, body and URL with
`gh issue view` and writes them to the new iteration file. Without the second argument the command behaves
exactly as today. The command's behaviour moves into a new `internal/next` package, `internal/cli/next.go`
keeps only argument handling and output, and the Usage text and `README.md` are updated.

## Decisions (resolved, do not revisit)

| Decision | Choice |
| --- | --- |
| How the issue is passed | Optional second positional argument: `planner next <plan-folder> [<issue>]`, matching `planner feedback <plan-folder> <pr>` |
| Accepted issue forms | Anything `gh issue view` accepts (a URL or a number); planner passes it through unchanged and does not validate it |
| Iteration file layout | `# Issue #<number>: <title>`, blank line, `<url>`, blank line, then the body with every line prefixed `> ` (as the feedback file quotes comments) |
| Empty or whitespace-only body | Write the heading and URL only, with no quoted section; not an error |
| Instruction line | None. No line such as "Address the issue below." |
| Plan after writing | No. `next` writes the file and prints its path, as today; it does not run the plan agent |
| Where the code lives | A new `internal/next` package that represents the whole `next` command behaviour: fetching and rendering the issue and creating the iteration file. `internal/cli/next.go` only parses arguments, calls it and prints the path |
| Docs | Update the `planner next` line in `Usage` (`internal/cli/root.go`) and the `### planner next` section of `README.md` |
| Commit | Yes |

## Files to create / change

- `internal/next/next.go` — new: `GH` interface, `Issue` type, `Fetch`, `(Issue).Markdown`, `Create`
- `internal/next/next_test.go` — new: unit tests for the package
- `internal/cli/next.go` — accept an optional issue argument and call `internal/next`
- `internal/cli/next_test.go` — update the usage test, add issue cases
- `internal/cli/root.go` — `Usage` line for `next`
- `internal/cli/root_test.go` — `fakeGH` gains an `issue` canned response and an `err` error mode
- `README.md` — `### planner next` section

`plan.NextIteration` stays in `internal/plan` (`feedback` uses it too).

## Implementation

### 1. `internal/next/next.go`

```go
// Package next creates the next iteration file in a plan folder, optionally from a GitHub issue.
package next

// GH runs gh and unmarshals its JSON output into v.
type GH interface {
	JSON(v any, args ...string) error
}

// Issue is what `gh issue view --json number,title,body,url` prints.
type Issue struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	URL    string `json:"url"`
}

// Fetch asks gh for the issue ref, which is anything `gh issue view` accepts.
func Fetch(client GH, ref string) (Issue, error)

// Markdown renders the issue as the body of an iteration file.
func (i Issue) Markdown() string

// Create writes content to the next ITERATION-<NNN>.md in folder and returns its path.
func Create(folder, content string) (string, error)
```

- `Fetch` calls `client.JSON(&issue, "issue", "view", ref, "--json", "number,title,body,url")` and returns the
  error unchanged (so gh's own messages — `gh.NotInstalled`, `gh failed: …` — reach the user).
- `Markdown`:
  - Start with `fmt.Sprintf("# Issue #%d: %s\n\n%s\n", i.Number, i.Title, i.URL)`.
  - Normalise the body: replace `\r\n` with `\n`, then trim `" \t\n\v\f\r\x00"` from both ends (the same set
    `internal/feedback` calls `rubyWhitespace`; define a local constant with that value).
  - If the trimmed body is empty, return the header as is.
  - Otherwise append `"\n"`, then each body line as `"> " + line` with trailing whitespace (same set) trimmed,
    so a blank body line becomes `>`; join the lines with `"\n"` and end with a single `"\n"`.
  - Example: number 12, title `Add login`, URL `https://github.com/o/r/issues/12`, body
    `"Users need to log in.\r\n\r\nUse OAuth.  \n"` renders as:

    ```
    # Issue #12: Add login

    https://github.com/o/r/issues/12

    > Users need to log in.
    >
    > Use OAuth.
    ```

    (the string is `"# Issue #12: Add login\n\nhttps://github.com/o/r/issues/12\n\n> Users need to log in.\n>\n> Use OAuth.\n"`).
- `Create` calls `plan.NextIteration(folder)`, writes `content` to that path with `os.WriteFile(path,
  []byte(content), 0o644)` and returns the path. An empty `content` writes an empty file, as `next` does today.

### 2. `internal/cli/next.go`

- `Use: "next <plan-folder> [<issue>]"`.
- `Short: "Create the next ITERATION-<NNN>.md in a plan folder, from a GitHub issue when one is given, and print
  the file's path"`.
- Usage error (`UsageError{}`) when `len(args)` is not 1 or 2, or any argument starts with `-`.
- Order of work:
  1. `folder := plan.TrimTrailingSlash(args[0])`; if `!isDir(folder)` return `errors.New(folder + " is not a
     directory")` — before calling gh.
  2. `content := ""`; if an issue argument was given, `issue, err := next.Fetch(env.GH, args[1])`, return `err`
     if set, then `content = issue.Markdown()`. On a gh error no file is written.
  3. `path, err := next.Create(folder, content)`; print `path` to `env.Stdout` with `fmt.Fprintln`.
- Remove the now-unused `os` import. Do not call the plan agent.

### 3. `internal/cli/root.go`

Change the Usage line `       planner next <plan-folder>` to `       planner next <plan-folder> [<issue>]`.

### 4. `internal/cli/root_test.go`

Add an `issue any` field and an `err error` field to `fakeGH`. In `JSON`, record the call first, then return
`g.err` when it is set. Otherwise pick `g.issue` when `args[0] == "issue"`, `g.view` when `args[0] == "pr"`,
otherwise `g.graphql`. `err` is nil by default, so existing `feedback` tests are unaffected.

### 5. Tests

`internal/next/next_test.go` (package `next`, testify, a small local fake `GH` recording args):

- `Fetch` "asks gh for the issue's number, title, body and URL": records
  `["issue", "view", "https://github.com/o/r/issues/12", "--json", "number,title,body,url"]` and returns the
  decoded `Issue`.
- `Fetch` "returns gh's error": the fake returns `errors.New("gh failed: not found")`; `Fetch` returns that error.
- `Markdown` "quotes the body under the heading and URL": the example from step 1, asserted as the exact string.
- `Markdown` "writes only the heading and URL when the body is blank": body `"  \n\t"` gives
  `"# Issue #12: Add login\n\nhttps://github.com/o/r/issues/12\n"`.
- `Create` "writes the content to the next iteration file and returns its path": in a `t.TempDir()` with
  `ITERATION-001.md`, returns `<dir>/ITERATION-002.md` with the content.
- `Create` "writes an empty file when the content is empty".

`internal/cli/next_test.go`:

- Change "raises a usage error with no arguments, two arguments or an option" to "raises a usage error with no
  arguments, three arguments or an option": `next`; `next folder 12 x`; `next --dir folder`; and
  `next folder --issue` (an option in second place).
- Existing cases without an issue stay as they are (they prove the no-issue behaviour is unchanged).
- New `t.Run("with an issue", …)` group, with `h.gh.issue = map[string]any{"number": 12, "title": "Add login",
  "body": "Users need to log in.", "url": "https://github.com/o/r/issues/12"}`:
  - "writes the issue to the next iteration file and prints its path": with `ITERATION-001.md` present, run
    `next folder https://github.com/o/r/issues/12`; exit 0; `ITERATION-002.md` equals
    `"# Issue #12: Add login\n\nhttps://github.com/o/r/issues/12\n\n> Users need to log in.\n"`; stdout is
    `"docs/plans/x/ITERATION-002.md\n"`.
  - "passes the issue to gh as given": run with `12`; `h.gh.calls` equals
    `[["issue", "view", "12", "--json", "number,title,body,url"]]`.
  - "does not call the plan agent": `h.agent.calls` is empty after a successful run.
  - "raises for a folder that is not a directory, without calling gh": `h.assertError("nope is not a directory",
    "next", "nope", "12")`; `h.gh.calls` is empty.
  - "raises gh's error and writes no file": with `ITERATION-001.md` present, set
    `h.gh.err = errors.New("gh failed: not found")`; `h.assertError("gh failed: not found", "next", folder,
    "12")`; then `assert.NoFileExists(t, folder+"/ITERATION-002.md")` and stdout is empty. Add `errors` to the
    file's imports.

The package test proves `Fetch` returns gh's error unchanged; the CLI test above proves that the CLI fetches
before it creates the file, so a gh failure leaves no `ITERATION-<NNN>.md` behind.

### 6. `README.md` (follow the repo's `update-readme` skill)

In `### planner next`:

- Code block: `planner next <plan-folder> [<issue>]`.
- After the existing sentence, add: `Given a GitHub issue, as a URL or number that `gh issue view` takes, it
  writes the issue's title, URL and quoted body to the new file instead. This needs the
  [GitHub CLI](https://cli.github.com) (`gh`) installed and logged in.`
- Add a second example line:
  `planner next docs/plans/202610271216-add-login https://github.com/o/r/issues/12  # => docs/plans/202610271216-add-login/ITERATION-002.md`

Update line 3's intro sentence only if it becomes untrue (it does not: `next` still creates an empty file
without an issue), so leave it.

## Verification

1. `make` — runs the `gofmt` check, `go vet`, `golangci-lint` and `go test ./...`; all must pass, including
   the new tests in `internal/next/next_test.go` and `internal/cli/next_test.go`.

Do not add `go install` or any step that writes outside the repository.

## Commit

Commit only after the change has been implemented and every Verification step passes. Never commit before.

Stage exactly:

- `internal/next/next.go`
- `internal/next/next_test.go`
- `internal/cli/next.go`
- `internal/cli/next_test.go`
- `internal/cli/root.go`
- `internal/cli/root_test.go`
- `README.md`
- `docs/plans/202612051739-next-command-improvments/ITERATION-001.md`
- `docs/plans/202612051739-next-command-improvments/PLAN-001.md`
- `docs/plans/202612051739-next-command-improvments/DECISIONS.md`

Suggested commit message:

```
Start an iteration from a GitHub issue with planner next

planner next only created an empty iteration file, so an issue's
text had to be copied in by hand.

- planner next <plan-folder> <issue> fetches the issue with
  gh issue view and writes its title, URL and quoted body to the
  new ITERATION-<NNN>.md. Without an issue it still writes an empty
  file.
- The next command's behaviour lives in a new internal/next package.

Assisted-by: Claude Code (Claude Opus 5.5, plan)
Assisted-by: Claude Code (Claude Opus 5.5, review)
```

---

## Stats

| Field | Value |
| --- | --- |
| Status | Completed |
| Started | 2026-12-05T18:07:48Z |
| Finished | 2026-12-05T18:08:29Z |
| Elapsed | 41s |
| Model | sonnet |
| Tokens | ~45k (estimate) |

---

## Stats

| Field | Value |
| --- | --- |
| Status | Completed |
| Started | 2026-12-05T18:21:02Z |
| Finished | 2026-12-05T18:21:28Z |
| Elapsed | 26s |
| Model | sonnet |
| Tokens | ~60k (estimate) |
