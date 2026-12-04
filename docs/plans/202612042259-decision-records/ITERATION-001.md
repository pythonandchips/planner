I want to implement the following TODO item.

- Keep a `DECISIONS.md` in each plan folder, or a decisions section in `TABLE-OF-CONTENT.md`, that lists the decisions still in force and notes which plan replaced each one. Today plans say "decisions from PLAN-002 to PLAN-013 still apply, except …", so you have to read every plan to know what stands.

## Acceptance criteria

The `DECISIONS.md` will be updated by the plan command at the end of a session.
The `DECISIONS.md` lists the decisions still in force and notes which plan replaced each one.
The `DECISIONS.md` must be read by the commands `plan`, `explore`, `review` before they run.
