# planner

planner manages a four-step workflow for working with a coding agent. Start with `planner new <name>`, which creates a plan folder with an empty `ITERATION-001.md`, `DECISIONS.md` and `TABLE-OF-CONTENT.md`, and write the task's brief in `ITERATION-001.md`. For each later iteration, `planner next <plan-folder>` creates the next empty `ITERATION-<NNN>.md`.

1. **Explore** (optional): an agent explores the codebase and gathers context for the task. `planner explore`
2. **Plan**: give the agent a specific task and shape the solution. `planner plan`
3. **Review** (optional): an agent reviews the plan and recommends improvements, optionally through a lens such as security or performance. `planner review`
4. **Run**: apply the plan to the codebase. `planner run`

## Install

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

## Usage

Run from the project root. A command that takes a file also takes a plan folder, and then uses the folder's latest file of the kinds it accepts.

`planner --help` (or `planner <command> --help`) shows help, `planner --version` the version, and `planner completion <shell>` prints a shell completion script.

### planner new

```sh
planner new [--dir <folder>] <given-name>
```

Creates a plan folder under `docs/plans/` with an empty `ITERATION-001.md`, `DECISIONS.md` and `TABLE-OF-CONTENT.md` in it, and prints the path of `ITERATION-001.md`.

- `--dir <folder>`, `-d`: create the plan folder under this folder, relative to the project root.

```sh
planner new "Add login"  # => docs/plans/202610271216-add-login/ITERATION-001.md
planner new --dir work/plans "Add login"  # => work/plans/202610271216-add-login/ITERATION-001.md
```

### planner next

```sh
planner next <plan-folder> [<issue>]
```

Creates the next empty `ITERATION-<NNN>.md` in a plan folder, numbered one past the highest `ITERATION-NNN.md` there (or `001` when there is none), and prints the file's path. Given a GitHub issue, as a URL or number that `gh issue view` takes, it writes the issue's title, URL and quoted body to the new file instead. This needs the [GitHub CLI](https://cli.github.com) (`gh`) installed and logged in.

When the issue is on a GitHub project, planner then moves its card to the `In progress` status. It asks which project when the issue is on more than one, and which status when the project has no `In progress`. Moving the card needs gh's `project` scope (`gh auth refresh -s project`); if the move fails, planner prints a warning and keeps the file.

```sh
planner next docs/plans/202610271216-add-login  # => docs/plans/202610271216-add-login/ITERATION-002.md
planner next docs/plans/202610271216-add-login https://github.com/o/r/issues/12  # => docs/plans/202610271216-add-login/ITERATION-002.md
```

### planner explore

```sh
planner explore [--model <model>] [--deep] <iteration-file|plan-folder>
```

Has the agent answer an `ITERATION-<N>.md` brief by exploring the code or data in rounds, checking in with you after each, and write a read-only `FINDINGS-<N>.md` next to it. It reads the decisions in force from the folder's `DECISIONS.md` before it starts. Planner appends the measured usage to the `FINDINGS-<N>.md` after the session.

- `--model <model>`, `-m`: default `opus`.
- `--deep`, `-d`: once you have clarified the brief and replied `Make it so`, the agent works on its own, researching and building spikes, and lists the spikes' branches in the findings. It first asks whether it can use git worktrees; if it cannot, it works on one local branch at a time in your checkout, hands work to at most one spike at a time, and pushes nothing.

### planner plan

```sh
planner plan <iteration-file|plan-folder>
```

Has the agent write the `PLAN-<N>.md` for an `ITERATION-<N>.md` next to it. It asks you about anything left open, including whether the plan should end in a commit. At the end it creates or updates the folder's `DECISIONS.md`, which lists the decisions in force and the ones a later plan replaced. If a new answer changes a decision in force, it asks you to confirm. After the session, planner appends a `## Stats` block with `Status: Completed` and the session's measured usage to the `ITERATION-<N>.md`: the start, finish and elapsed time, models, tokens, cost and exit code, read from the claude session transcript under `~/.claude/projects`.

### planner feedback

```sh
planner feedback <plan-folder> <pr>
```

Writes a pull request's open review comments to the next `ITERATION-<NNN>.md` in a plan folder, prints the file's path, then plans it as `planner plan` does. It needs the [GitHub CLI](https://cli.github.com) (`gh`) installed and logged in; `<pr>` is a number, URL or branch, as `gh pr view` takes it.

The file holds the unresolved inline threads that are not outdated, the review summaries and the conversation comments, each with its author, so the folder makes sense without GitHub. When there are none, it writes nothing.

### planner review

```sh
planner review [--model <model>] [--lens <text>|-] <file|plan-folder>
```

Has the agent review a `PLAN-<N>.md` or `FINDINGS-<N>.md` against the code and write `REVIEW-<N>.md` next to it. Ask in the session and it applies its suggestions to the plan. For a plan, it reads the decisions in force from the folder's `DECISIONS.md` and reports anything in the plan that goes against them, whatever the lens. Planner appends the measured usage to the `REVIEW-<N>.md` after the session.

- `--model <model>`, `-m`: default `opus`.
- `--lens <text>`, `-l`: narrow the review, for example to security or performance; `--lens -` reads it from stdin.

### planner run

```sh
planner run [--model <model>] [--print] <plan-file|plan-folder>
```

Has the agent implement a `PLAN-<N>.md` exactly, fixing failing verification steps or stopping to explain, then append deviations and its status to the plan. Planner then appends the measured usage. It commits only when the plan says to.

- `--model <model>`, `-m`: default `sonnet`.
- `--print`, `-p`: print the prompt, model and allowed tools as JSON instead, to run with your own `claude` command.

### planner summarise

```sh
planner summarise [--model <model>] [--brief <text>|-] <file|plan-folder>
```

Has the agent summarise a `PLAN-<N>.md`, `REVIEW-<N>.md` or `FINDINGS-<N>.md` in the format the brief asks for (markdown, a diagram, a slide deck ...). The summary comes back in the session, or is written to `SUMMARY-<N>.<ext>` next to the file when the brief asks for it on disk. Planner prints the measured usage to stderr after the session.

- `--model <model>`, `-m`: default `opus`.
- `--brief <text>`, `-b`: what to summarise and how; `--brief -` reads it from stdin. Without it you get a short markdown summary.

### planner toc

```sh
planner toc [--model <model>] <plan-folder>
```

Has the agent write `TABLE-OF-CONTENT.md` in a plan folder, replacing any existing one. Planner prints the measured usage to stderr after the session.

- `--model <model>`, `-m`: default `haiku`.

### planner skills

```sh
planner skills list
planner skills install [--global] [--only <slug>,...]
```

`list` lists the skills planner ships. `install` copies them into `.claude/skills`, asking before replacing a skill that has changed.

- `--global`: install into `~/.claude/skills` instead.
- `--only <slug>,...`: install only these skills.

## Skills

These ship with planner and are installed with `planner skills install`.

- `commit-message`: makes the agent write commit messages in plain English, with a body that says what changed and why, an `Assisted-by:` trailer instead of `Co-Authored-By:`, and the usual subject and wrapping rules.
- `writing-erb`: makes the agent test a condition once in ERB templates, with `if`/`else` around the element and each branch holding the complete markup for that case, while a condition used only once stays inline.
- `writing-rspec`: makes the agent write spec descriptions that say what the code does, not how, in the present tense without "should", and use separate `expect` lines instead of `.and` matchers, and set up test objects with `let!` or `let` instead of in `before` blocks.
- `writing-rspec-controller-specs`: makes the agent write Rails controller and request specs with the request on the first line of each example, the response status checked first, and one example per request.
- `writing-todos`: makes the agent add todo items for later work to `docs/TODO.md` or a plan folder's `TODO.md` in at most three plain sentences, citing the iteration, findings, plan or review file they came from, and remove them when the work is done.

## Development

```sh
make  # gofmt check, go vet, golangci-lint, tests
```

## Contributing

- Every pull request must include an iteration file and a plan file created with planner, in their plan folder under `docs/plans/`.
- Run `make` before opening it.
- Plan folders from the Ruby version are in `docs/archive/`.
