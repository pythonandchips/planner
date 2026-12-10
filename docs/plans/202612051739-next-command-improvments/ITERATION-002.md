When the next command is given a issue which is part of a project then move the card to the "In progress" state. 

If "In progress" is not an available state list the states and ask if it is to be moved

## Acceptance criteria

Given a Github issue 
And it is attached to a project 
When the iteration file is created
Then move the issue to "In progress"

Given a Github issue 
And it is not attached to a project
When the iteration file is created
Then do not move the issue to a project

Given a Github issue 
And it is attached to a project
And the project does not have an "In progress" state
When the iteration file is created
Then list the states on the project
And include an option to not move the issue

Given a Github issue 
And it is attached to a project
And the card is not in a "Ready" state
Before the iteration file is created
Then ask the user if they want to continue

---

## Stats

| Field | Value |
| --- | --- |
| Status | Completed |

### Usage

| Field | Value |
| --- | --- |
| Started | 2026-12-10T22:20:19Z |
| Finished | 2026-12-10T22:30:28Z |
| Elapsed | 10m 9s |
| Model | claude-haiku-5-5, claude-opus-5-5 |
| Input tokens | 6,629 |
| Output tokens | 24,019 |
| Cache read tokens | 1,038,626 |
| Cache write tokens | 68,944 |
| Cost | $1.24 |
| Exit code | 0 |
