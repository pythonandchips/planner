---
name: verify-planner
description: Rules for the Verification section of a planner PLAN-*.md. Use when writing or reviewing a plan in this repo. Verification steps must never write outside the repo, so never add `go install`; `make` is the check.
---

# Verify Planner

The agent cannot write outside this repo. Any Verification step that
does (for example `go install`) is blocked. Go's own build and module
caches are the only exception.

## Writing a plan

- Never add a Verification step that writes outside the repo, apart
  from Go's build and module caches. That includes `go install` in any
  form.
- `make` is the check.

## Reviewing a plan

- Flag any Verification step that writes outside the repo as a problem
  in the review: it will be blocked.
- Suggest removing it and relying on `make`.
