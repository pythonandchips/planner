We have been building the `planner` cli tool for helping with a structure AI workflow. It was initially built in `ruby` for fast prototyping but now I want to move it to `go` so that version management becomes less of an issue.

The current ruby version lives in `planner-ruby` the new go version is to be written to `@planner-go` 

## Acceptance criteria

The behaviour of the `go` version matches the `ruby` version
The new `go` version must use idiomatic go and not just a copy of ruby
The history in the `docs/plans` folder is to be retained as `docs/archive`
A `docs/decisions` must be written with a reasoning for moving from `ruby` to `go`
The readme is to be updated with update install steps
