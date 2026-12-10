# PLAN-002 — Move the issue's project card to "In progress" with `planner next`

`planner next <plan-folder> <issue>` writes the issue to a new `ITERATION-<NNN>.md`. After that, when the issue
is on a GitHub project (Projects v2), planner moves the issue's card to the project's "In progress" status. When
the issue is on several projects it asks which one. When the project has no "In progress" status it lists the
project's statuses with a "Do not move" option. A failed move only warns, so the new file is always kept. The
brief's "card is not in Ready" criterion is left out and recorded as a plan todo. `planner next` without an issue
is unchanged.

## Decisions (resolved, do not revisit)

| Decision | Choice |
| --- | --- |
| Issue on several projects | Ask which project (numbered list with `0) Do not move`). When the issue is on exactly one project, use it without asking |
| Status name matching | Case-insensitive (`In progress`, `In Progress` and `IN PROGRESS` all match) |
| "Card is not in Ready" criterion | Not implemented. Add a plan todo to define it better later |
| Choice prompts | Numbered list ending `  0) Do not move` and `Choice: `. A blank or invalid answer prints the question and list again. End of input means do not move |
| Prompt output | Prompts, warnings and the move message go to stderr. Stdout stays only the file's path |
| Message after a move | `Moved #<number> to <status> in <project>` on stderr |
| Project kinds | Projects v2 (`projectItems`) only; classic project boards are ignored. A project with no single-select `Status` field prints `Not moved: <project> has no Status field` on stderr, exit 0 |
| Move flow and failures | Fetch the issue as today (a failure is an error and writes no file). Write the file and print its path, then query the project items and move. A gh failure in the query or the move prints `Not moved: <gh error>` on stderr, keeps the file, exit 0. A card whose status already matches "In progress" is left alone, with no output |
| README | Add one or two sentences to `### planner next`, including that the move needs gh's `project` scope |
| DECISIONS.md | Remove all eight PLAN-001 rows (they are now recorded in the code and README); add none of this plan's rows |
| Manual check: run `planner next` on a real issue on a project and confirm the card moves | Leave out |
| Commit | Yes |

## Files to create / change

- `internal/next/next.go`: `Issue` gains `ID`; `Fetch` also asks for `id`; new `ProjectQuery`, `MoveMutation`
  and `Move`
- `internal/next/next_test.go`: update the `Fetch` test; add `TestMove` with a project fake
- `internal/cli/next.go`: after printing the path, call `next.Move` when an issue was given
- `internal/cli/next_test.go`: update the gh-args test; add move cases
- `internal/cli/root_test.go`: `fakeGH` gains a `graphqlErr` field
- `README.md`: `### planner next` section
- `docs/plans/202612051739-next-command-improvments/TODO.md`: new plan todo for the "Ready" criterion

`internal/cli/root.go` `Usage` does not change.

## Implementation

### 1. `internal/next/next.go`

**Issue and Fetch.** Add `ID string \`json:"id"\`` as the first field of `Issue`. Update the doc comment to
`` `gh issue view --json id,number,title,body,url` ``. In `Fetch`, change the field list to
`"id,number,title,body,url"`.

**GraphQL text.** Add two exported constants:

```go
// ProjectQuery asks for the Projects v2 items of the issue with node ID $id, with each project's Status field
// and options and the item's current status.
const ProjectQuery = `query($id: ID!) {
  node(id: $id) {
    ... on Issue {
      projectItems(first: 100, includeArchived: false) {
        nodes {
          id
          project {
            id
            title
            field(name: "Status") {
              ... on ProjectV2SingleSelectField { id options { id name } }
            }
          }
          fieldValueByName(name: "Status") {
            ... on ProjectV2ItemFieldSingleSelectValue { name }
          }
        }
      }
    }
  }
}`

// MoveMutation sets a project item's single-select field to an option.
const MoveMutation = `mutation($project: ID!, $item: ID!, $field: ID!, $option: String!) {
  updateProjectV2ItemFieldValue(input: {projectId: $project, itemId: $item, fieldId: $field,
    value: {singleSelectOptionId: $option}}) {
    projectV2Item { id }
  }
}`
```

**Unexported types** for the query response (`gh api graphql` prints `{"data": …}`):

```go
type option struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type item struct {
	ID      string `json:"id"`
	Project struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Field struct {
			ID      string   `json:"id"`
			Options []option `json:"options"`
		} `json:"field"`
	} `json:"project"`
	Status struct {
		Name string `json:"name"`
	} `json:"fieldValueByName"`
}

type projectItems struct {
	Data struct {
		Node struct {
			ProjectItems struct {
				Nodes []item `json:"nodes"`
			} `json:"projectItems"`
		} `json:"node"`
	} `json:"data"`
}
```

A project without a single-select `Status` field gives `field: null` or `{}`, so `Field.ID` is `""`.

**Move.** Add the constant `inProgress = "In progress"` and:

```go
// Move moves the issue's project card to "In progress", asking on in which project or status to use when that
// is not clear, and writing prompts and a message to out. It returns why the card was not moved, if it was not.
func Move(client GH, issue Issue, in io.Reader, out io.Writer) error
```

In order:

1. `host`: parse `issue.URL` with `net/url` and take `.Host`; return the parse error.
2. Run `client.JSON(&resp, "api", "graphql", "--hostname", host, "-f", "query="+ProjectQuery, "-f",
   "id="+issue.ID)` into a `projectItems`; return gh's error unchanged.
3. `items := resp.Data.Node.ProjectItems.Nodes`. If empty, return `nil` (nothing printed).
4. `reader := bufio.NewReader(in)` (one reader for both prompts).
5. Pick the item: with one item, use it. Otherwise call
   `choose(reader, out, fmt.Sprintf("Which project should #%d move in?", issue.Number), <project titles>)`;
   on `0` return `nil`; else use `items[n-1]`.
6. If `chosen.Project.Field.ID == ""`, return `fmt.Errorf("%s has no Status field", title)`.
7. If `strings.EqualFold(chosen.Status.Name, inProgress)`, return `nil`.
8. Pick the option: the first option whose name `strings.EqualFold`s `inProgress`. If there is none, call
   `choose(reader, out, fmt.Sprintf("%s has no %s status. Which status should #%d move to?", title, inProgress,
   issue.Number), <option names>)`; on `0` return `nil`; else use `options[n-1]`.
9. Run `client.JSON(&moved, "api", "graphql", "--hostname", host, "-f", "query="+MoveMutation, "-f",
   "project="+projectID, "-f", "item="+itemID, "-f", "field="+fieldID, "-f", "option="+optionID)` with
   `var moved any`; return gh's error unchanged.
10. Print `fmt.Fprintf(out, "Moved #%d to %s in %s\n", issue.Number, option.Name, title)`, where the status is
    the option's own name as GitHub spells it; return `nil`.

**choose** (unexported) `func choose(reader *bufio.Reader, out io.Writer, question string, names []string) int`:
loop: write `question + "\n"`, then `fmt.Sprintf("  %d) %s\n", i+1, name)` for each name, then
`"  0) Do not move\nChoice: "`. Read `line, err := reader.ReadString('\n')`, trim it with `rubyWhitespace`,
and `strconv.Atoi` it. If that gives a number from 0 to `len(names)`, return it (check this before `err`, so a
last line with no newline still counts). Otherwise, if `err != nil` (end of input), return `0`. Otherwise loop
and ask again.

Example for an issue on two projects, answering `2`:

```
Which project should #12 move in?
  1) Roadmap
  2) Bugs
  0) Do not move
Choice: Moved #12 to In progress in Bugs
```

### 2. `internal/cli/next.go`

- Declare `var issue next.Issue` before the `if len(args) == 2` block and assign the fetched issue to it (use
  `var err error` / `issue, err = …` so the outer variable is set).
- After the `fmt.Fprintln(env.Stdout, path)` call (return its error if set), when `len(args) == 2`:

  ```go
  if err := next.Move(env.GH, issue, env.Stdin, env.Stderr); err != nil {
      _, _ = fmt.Fprintf(env.Stderr, "Not moved: %s\n", err)
  }
  ```

  then `return nil`. A failed move never changes the exit code.
- `Use`, `Short` and the usage checks stay as they are.

### 3. `internal/cli/root_test.go`

Add a `graphqlErr error` field to `fakeGH`. In `JSON`, after the `g.err` check, return `g.graphqlErr` when it is
set and `args[0] == "api"`. With `g.graphql` nil, `api` calls decode `null`, which leaves the response empty: no
project items, so no move. Existing tests are unaffected.

### 4. `internal/next/next_test.go`

- `TestFetch` "asks gh for the issue's ID, number, title, body and URL" (rename): add `"id": "I_1"` to the
  data, expect args `{"issue", "view", url, "--json", "id,number,title,body,url"}` and `ID: "I_1"` in the
  `Issue`.
- Add a fake for `Move`:

  ```go
  // projectGH returns the given project items for the query, fails the query or the move when told to, and
  // records the arguments it was called with.
  type projectGH struct {
  	items             []any
  	queryErr, moveErr error
  	calls             [][]string
  }
  ```

  `JSON` records `args`; if `slices.Contains(args, "query="+MoveMutation)` it returns `moveErr`; otherwise it
  returns `queryErr` when set, else marshals
  `{"data": {"node": {"projectItems": {"nodes": items}}}}` into `v`.
- Helper `projectItem(title, status string, options ...string) map[string]any`: item ID `"PVTI_"+title`,
  project ID `"P_"+title`, title `title`, field `{"id": "F_"+title, "options": [{"id": "opt-"+name, "name":
  name} …]}`, or `nil` when no options are given, and `fieldValueByName` `{"name": status}`.
- `issue := Issue{ID: "I_1", Number: 12, Title: "Add login", URL: url}`; `moveArgs(title, option string)`
  builds `{"api", "graphql", "--hostname", "github.com", "-f", "query=" + MoveMutation, "-f", "project=P_" +
  title, "-f", "item=PVTI_" + title, "-f", "field=F_" + title, "-f", "option=opt-" + option}`.

`TestMove` examples (input from `strings.NewReader`, output in a `bytes.Buffer`):

- "asks gh for the issue's project items on the issue's host": `calls[0]` equals `{"api", "graphql",
  "--hostname", "github.com", "-f", "query=" + ProjectQuery, "-f", "id=I_1"}`.
- "does nothing when the issue is on no project": no items; nil error, one call, empty output.
- "moves the card to the In progress status and says so": one item `projectItem("Roadmap", "Todo", "Todo", "In
  Progress")`; nil error; `calls[1]` equals `moveArgs("Roadmap", "In Progress")`; output is
  `"Moved #12 to In Progress in Roadmap\n"`.
- "leaves a card that is already In progress": status `"in progress"`, options `"Todo", "In progress"`; nil
  error, one call, empty output.
- "returns an error when the project has no Status field": `projectItem("Roadmap", "")`; error message
  `"Roadmap has no Status field"`; one call.
- "asks which project when the issue is on several": items Roadmap and Bugs (each with options `"Todo", "In
  progress"`), input `"2\n"`; `calls[1]` equals `moveArgs("Bugs", "In progress")`; output equals the example in
  step 1.
- "asks again after a blank or invalid choice": same items, input `"\nx\n3\n1\n"`; `strings.Count(output,
  "Which project should #12 move in?")` is 4; `calls[1]` equals `moveArgs("Roadmap", "In progress")`.
- "does not move when the choice is 0": same items, input `"0\n"`; nil error, one call.
- "does not move when the input ends": same items, input `""`; nil error, one call; output ends with
  `"Choice: "`.
- "asks which status when the project has no In progress status": one item `projectItem("Roadmap", "Todo",
  "Todo", "Doing", "Done")`, input `"2\n"`; `calls[1]` equals `moveArgs("Roadmap", "Doing")`; output is
  exactly:

  ```
  Roadmap has no In progress status. Which status should #12 move to?
    1) Todo
    2) Doing
    3) Done
    0) Do not move
  Choice: Moved #12 to Doing in Roadmap
  ```

  (ending with one `\n`).
- "returns gh's error from the query": `queryErr` set; that error is returned.
- "returns gh's error from the move": one movable item, `moveErr` set; that error is returned; output empty.

### 5. `internal/cli/next_test.go` (in the `with an issue` group)

- Add `"id": "I_1"` to `h.gh.issue` in `withIssue`.
- "passes the issue to gh as given": assert `h.gh.calls[0]` equals `{"issue", "view", "12", "--json",
  "id,number,title,body,url"}` (an `api` call now follows it).
- "writes the issue to the next iteration file and prints its path": also assert `h.stderr` is empty (no
  project items, so no move and no message).
- New "moves the issue's card to In progress and says so on stderr": set `h.gh.graphql` to
  `{"data": {"node": {"projectItems": {"nodes": [{"id": "PVTI_1", "project": {"id": "P_1", "title":
  "Roadmap", "field": {"id": "F_1", "options": [{"id": "O_1", "name": "Todo"}, {"id": "O_2", "name": "In
  progress"}]}}, "fieldValueByName": {"name": "Todo"}}]}}}}`; run `next folder 12`; exit 0; stdout is
  `"docs/plans/x/ITERATION-001.md\n"`; stderr is `"Moved #12 to In progress in Roadmap\n"`; the last call
  contains `"option=O_2"`.
- New "warns and keeps the file when gh cannot move the card": `h.gh.graphqlErr = errors.New("gh failed:
  missing scope")`; run `next folder 12`; exit 0; `ITERATION-001.md` exists; stdout is the path; stderr is
  `"Not moved: gh failed: missing scope\n"`.

### 6. `README.md` (follow the repo's `update-readme` skill)

In `### planner next`, after the paragraph that ends "installed and logged in.", add:

`When the issue is on a GitHub project, planner then moves its card to the `In progress` status. It asks which
project when the issue is on more than one, and which status when the project has no `In progress`. Moving the
card needs gh's `project` scope (`gh auth refresh -s project`); if the move fails, planner prints a warning and
keeps the file.`

### 7. `docs/plans/202612051739-next-command-improvments/TODO.md` (follow the `writing-todos` skill)

The file does not exist: create it with `# TODO`, a blank line, and this item:

`- Decide what `planner next` should do when the issue's project card is not in the `Ready` status before it
writes the iteration file. The brief asked to ask the user whether to continue, but the rule was not clear
enough to build. From [ITERATION-002.md](ITERATION-002.md).`

## Verification

1. `make`: runs the `gofmt` check, `go vet`, `golangci-lint` and `go test ./...`. All must pass, including the
   new tests in `internal/next/next_test.go` and `internal/cli/next_test.go`.

Do not add `go install` or any step that writes outside the repository, and do not run `planner next` against
a real GitHub issue.

## Commit

Commit only after the change has been implemented and every Verification step passes. Never commit before.

Stage exactly:

- `internal/next/next.go`
- `internal/next/next_test.go`
- `internal/cli/next.go`
- `internal/cli/next_test.go`
- `internal/cli/root_test.go`
- `README.md`
- `docs/plans/202612051739-next-command-improvments/TODO.md`
- `docs/plans/202612051739-next-command-improvments/ITERATION-002.md`
- `docs/plans/202612051739-next-command-improvments/PLAN-002.md`
- `docs/plans/202612051739-next-command-improvments/DECISIONS.md`

Suggested commit message:

```
Move the issue's project card to In progress in planner next

Starting an iteration from an issue left its project card where it
was, so it had to be moved by hand.

- After writing the iteration file, planner next moves the issue's
  Projects card to In progress. It asks which project when there
  are several, and which status when there is no In progress.
- A failed move only warns on stderr; the file is kept.
- The "card is not Ready" check is left as a plan todo.

Assisted-by: Claude Code (Claude Opus 5.5, plan)
```

## Deviations

- `make` (`go vet`) failed because `next.go`'s new `net/url` import clashed with the package-level `url`
  constant in `internal/next/next_test.go`; changed `internal/next/next.go` to import `net/url` as `neturl`

---

## Stats

| Field | Value |
| --- | --- |
| Status | Completed |

### Usage

| Field | Value |
| --- | --- |
| Started | 2026-12-10T22:30:40Z |
| Finished | 2026-12-10T22:32:22Z |
| Elapsed | 1m 41s |
| Model | claude-haiku-5-5, claude-sonnet-5-5 |
| Input tokens | 11,397 |
| Output tokens | 10,297 |
| Cache read tokens | 613,192 |
| Cache write tokens | 49,779 |
| Cost | $0.37 |
| Exit code | 0 |
