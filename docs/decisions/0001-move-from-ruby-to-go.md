# 0001 — Move planner from Ruby to Go

Status: Accepted

Date: 2026-12-04

## Context

planner was written in Ruby so it could be prototyped quickly. Installing it needs a matching Ruby, bundler and a
gem install, and keeping those versions in step across projects and toolchains has become the main pain of using
it.

## Decision

Rewrite planner in Go as one static binary, with the module `github.com/pythonandchips/planner`, installed with
`go install`. The Go version keeps the Ruby version's behaviour: the same commands, arguments, prompts, files,
output and exit codes. The Ruby plan history is kept in `docs/archive/`.

## Consequences

Good:

- There is no language runtime to install or manage.
- planner is a single static binary.
- It starts up faster.
- The command set has settled now the prototype phase is over, so a rewrite is not chasing a moving target.
- Go TUI libraries such as Bubble Tea are available for the interactive features planned next.
- claude now runs as a child process instead of replacing planner, which leaves room to record usage stats after
  it exits.

Costs:

- The rewrite itself.
- Go code is more verbose than the Ruby it replaces.
- The Ruby-specific skills planner ships (`writing-erb`, `writing-rspec`, `writing-rspec-controller-specs`) are no
  longer used to build planner itself.

Known deviations from the Ruby version:

1. `--help`/`-h` on any command, `planner help [cmd]`, `planner completion <shell>` and `planner --version` print
   to stdout and exit 0. In Ruby, the top level, `plan`, `next`, `feedback` and `skills list` treated them as usage
   errors. The commands that take flags (`new`, `run`, `review`, `explore`, `summarise`, `toc`, `skills install`)
   already printed OptionParser's own help to stdout and exited 0 on `--help`, so for those only the help text
   changes.
2. Abbreviated long flags (`--mod opus`) are a usage error (Ruby's OptionParser accepted them).
3. Any argument that looks like a flag but isn't defined (for example `planner plan --x`) is a usage error: the
   usage text on stderr, exit 1. Ruby gave a `[planner] …` message for `plan`, which has no flags.
4. `claude` missing from PATH prints
   `[planner] claude is not installed; see https://docs.claude.com/en/docs/claude-code` and exits 1 instead of
   crashing.
