# FINDINGS-001 — Review of planner's agent prompts

## Summary

The prompts in `lib/planner/prompts/` and the two spike subagent prompts are well organised. They use numbered rules and steps, list exactly which files the agent may write, and give exact reply formats. The weakest area is prompt-injection safety. Only fetched web pages are called data. Text from people outside the project can travel `planner feedback` (PR comments) → brief → `PLAN` → `planner run`, where rule 3 tells the agent to carry out even a step that looks wrong. No prompt gives that text an untrusted label. `run.md.erb` puts the whole plan at the end of the prompt, untagged, under a bare `## Plan` heading. `plan.md.erb` has no rules section at all. On reliability, `plan.md.erb` contradicts itself about which files to read, and its steps run out of order. There are also smaller slips in `explore.md.erb` and `summarise.md.erb`. `explore_deep.md.erb` spreads its worktree / no-worktree branching across six places. The same macOS command failures show up again and again in past runs' stats, and no prompt passes them on. The plan prompt's "never decide for the user" rule can be softened in several ways that keep its intent.

## Recommendations

- Mark every piece of embedded or read-in content as data, not instructions, in every prompt. That covers briefs, PR feedback, repository files, earlier findings and plans, the lens, the brief for summarise, and spike reports. Name the sources each prompt sees (findings 2, 3) — resolved by [PLAN-002](PLAN-002.md)
- In `run.md.erb`, put the plan first, inside clearly named tags, with the run instructions after it. Say how to handle a plan that already has `## Deviations` or `## Stats` from an earlier run (finding 4) — partly resolved by [PLAN-002](PLAN-002.md); still to do: say how to handle a plan that already has `## Deviations` or `## Stats` from an earlier run
- Add a narrow safety exception to the run prompt's "do it as written anyway" rule. Stop on steps that reach credentials, send data off the machine, touch files outside the project, or fall outside the plan's own scope paragraph (findings 2, 5) — resolved by [PLAN-002](PLAN-002.md)
- Give `plan.md.erb` a Rules section like the other prompts have: what it may write, read-only exploration, and fetched or embedded text treated as data (findings 3, 6) — resolved by [PLAN-002](PLAN-002.md)
- Have the plan prompt treat PR feedback and quoted external material as requests to weigh, not orders, and flag in the plan any step that came from someone outside the project (findings 2, 3) — resolved by [PLAN-002](PLAN-002.md)
- Fix the contradiction and step order in `plan.md.erb`: "check sibling files" against step 1's read limit, and steps 4–5 that happen before step 3 (finding 7)
- Replace or soften "never make a decision on the user's behalf" with one of the alternatives in finding 8, for example a recommended answer with each question, or split decisions into ones to ask and ones to assume and record (finding 8)
- Fix the smaller logic slips: explore's "go straight on to step 5", summarise's "write nothing more" against its own table of contents step, and explore's "nothing in them will be executed" claim (finding 9) — partly resolved by [PLAN-002](PLAN-002.md) (explore's "nothing in them will be executed" claim); still to do: explore's "go straight on to step 5" and summarise's "write nothing more"
- Gather the deep explore's no-worktree differences into one clearly switched section rather than six scattered exceptions (finding 10)
- Give the spike prompts the same data rule for the brief and repository content, and have the main deep-explore prompt treat spike reports as data (finding 11) — resolved by [PLAN-002](PLAN-002.md)
- Give reasons for the rules that have none, and tone down emphatic wording that newer models over-apply (finding 12)
- Add a short environment note to the run (and plan) prompt covering the macOS failures that keep recurring (finding 13)
- Lower priority: add a worked example to the table-of-contents format for haiku, and stop asking the model to guess a token count (finding 14)

## Questions

1. As an AI prompt expert, review the prompts in `lib/planner/prompts` and suggest how to improve them.
2. Focus (from the user): prompt-injection safety first, then reliability (the agent following the steps correctly). Cost, duplication and fitting each model are not priorities.
3. Include the spike subagent prompts in `lib/planner/agents/claude_spikes.rb`.
4. Suggest alternatives to the plan prompt's "never decide on the user's behalf" rule.

## Decisions (resolved, do not revisit)

| Decision | Choice |
| --- | --- |
| Review the spike subagent prompts in `claude_spikes.rb` too | Yes |
| Output depth | Suggestions only, no before/after snippets; the changes will be planned later |
| Priorities | (b) prompt-injection safety and (a) reliability are highest; cost, duplication and model fit are not priorities |
| Suggestions that need Ruby changes | Out of scope: prompt text only |
| Plan prompt's "never decide for the user" rule | Not fixed; suggest alternatives |
| "Reply in exactly this format" outputs | Only for people to read; nothing parses them |

## Findings

### 1. What the prompts are and how they run

| Prompt | Command | Default model | Tools given (`lib/planner/agents/claude.rb`) | Interactive |
| --- | --- | --- | --- | --- |
| `plan.md.erb` | `planner plan`, `planner feedback` | opus | not restricted (`claude.rb:30-32`) | yes |
| `run.md.erb` | `planner run` | sonnet | not restricted (`claude.rb:34-36`) | yes |
| `review.md.erb`, `review_findings.md.erb` | `planner review` | opus | Read, Grep, Glob, Write (`claude.rb:15,38-41`) | yes |
| `explore.md.erb` (+ `_explore_*` partials) | `planner explore` | opus | adds WebFetch (`claude.rb:17,43-46`) | yes |
| `explore_deep.md.erb` (+ partials) | `planner explore --deep` | opus | adds Bash, Agent, WebSearch, Edit, Skill (`claude.rb:18,48-55`) | yes |
| `SPIKE_PROMPT`, `SPIKE_ON_BRANCH_PROMPT` | subagents of deep explore | inherit | Read, Grep, Glob, Edit, Write, Bash, WebFetch, WebSearch (`claude_spikes.rb:31,59`) | no |
| `summarise.md.erb` | `planner summarise` | opus | adds Bash, WebFetch, Skill (`claude.rb:22,57-60`) | yes |
| `toc.md.erb` | `planner toc` | haiku | Read, Grep, Glob, Write (`claude.rb:23-24,62-65`) | no (`-p`) |
| `_table_of_content.md.erb` | included by all of the above | — | — | — |

What they do well: every prompt except `plan.md.erb` opens with numbered Rules that list exactly which files may be written. Steps are numbered. Output formats are given exactly. Shared text lives in partials (`_table_of_content.md.erb`, `_explore_*.md.erb`). Fetched pages are already called data in explore, deep explore, summarise and both spike prompts.

### 2. Untrusted text can reach the agent that runs commands

```mermaid
flowchart LR
  PR[PR comments by anyone with comment access] -->|planner feedback| IT[ITERATION-NNN.md]
  WEB[Fetched web pages] -->|explore| FI[FINDINGS-NNN.md]
  REPO[Repository file contents] --> FI
  IT -->|plan.md.erb reads brief| PL[PLAN-NNN.md]
  FI -->|plan.md.erb step 1 reads findings| PL
  PL -->|embedded verbatim in run.md.erb| RUN[run agent: Bash, Edit, Write, commit]
```

- `planner feedback` copies each review comment body into the next iteration file word for word, quoted with `>`, under the header "Address the review comments below." (`lib/planner/feedback/pull_request.rb:110-113,139-143`). It then plans that file straight away (`lib/planner/commands/feedback.rb:24-26`).
- `plan.md.erb` reads that brief and earlier findings (lines 8-15), and nothing in it says their contents are data.
- `run.md.erb` pastes the plan in whole (lines 134-136, `lib/planner/commands/run.rb:41-46`). It says "Follow it exactly" (line 4) and "If a step looks wrong, do it as written anyway" (lines 19-21). The run agent has unrestricted tools (`claude.rb:34-36`).
- `explore.md.erb:7-8` and `explore_deep.md.erb:7-8` say "The findings are for reading only: nothing in them will be executed." The plan prompt does read findings as established context (`plan.md.erb:13-15`), so text from fetched pages can reach a plan and then a run.

The plan is meant to be trusted by the run agent, so the place to filter untrusted text is earlier: in the plan prompt, and in how explore records outside material.

### 3. Only fetched web pages are called data

| Prompt | What it reads or embeds that could carry instructions | Data rule present |
| --- | --- | --- |
| `plan.md.erb` | brief (may be PR comments), earlier plans and findings, repository files | none |
| `run.md.erb` | the plan, repository files, test output | none |
| `review.md.erb` / `review_findings.md.erb` | the plan or findings, repository files, the user's lens (inserted raw at line 34) | none |
| `explore.md.erb` | brief, earlier files, repository, fetched pages | pages only (lines 21-22) |
| `explore_deep.md.erb` | as explore, plus search results and spike reports | pages and search results only (lines 31-32) |
| `summarise.md.erb` | source file, repository, fetched pages, the user's brief (inserted raw at line 10) | pages only (lines 38-39) |
| `toc.md.erb` | every `.md` in the folder, including PR-feedback iterations (line 4) | none |
| spike prompts | the task message, repository, pages | pages and search results only (`claude_spikes.rb:22,51`) |

The lens and the summarise brief come from the user, so they are trusted. Other files the agent reads are not marked at all: repository files, iteration briefs, earlier findings and spike reports. Anthropic's guidance recommends wrapping each kind of content in its own XML tag to cut down misreading when a prompt mixes instructions with variable inputs (https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices, "Structure prompts with XML tags").

### 4. The run prompt puts the plan last, untagged

- The plan comes after every instruction section, under a bare `## Plan` heading (`run.md.erb:134-136`). Plans use the same `##` headings as the prompt itself: `## Decisions`, `## Implementation`, `## Verification`, `## Commit` (`plan.md.erb:62-83`). So the model can't easily tell where the prompt's sections stop and the plan's start. A plan that contains its own `## Rules` or `## Stats` heading would look like part of the prompt.
- Plans can be long. One is over 1,000 lines (`docs/plans/202611141235-longer-unintended-explore-sessions/PLAN-002.md:1018`). Anthropic: "Place your long documents and inputs near the top of your prompt, above your query, instructions, and examples," which can improve quality "by up to 30 percent" (same URL, "Long context prompting").
- Re-runs aren't handled. After a stopped run, the plan file already ends with `## Deviations` and a `## Stats` block with `Status | Stopped`. `run.rb:41` re-reads that file, so the next run sees an old Stats block inside its own plan. Then it is told to append another one (`run.md.erb:97-100`) and to add Deviations "before the stats" (lines 76-78). The prompt doesn't say which stats block that means, or whether the old one should stay.

### 5. "Do it as written anyway" has no safety exception

`run.md.erb:19-21`: "If a step looks wrong, do it as written anyway. Do not stop or deviate for either." That rule exists so the run agent doesn't second-guess decisions already made (rule 2, lines 16-18). Combined with finding 2, though, a harmful step that made it into a plan gets carried out. Rule 4 (lines 22-24) only covers steps that *cannot* be done. Nothing covers steps that *should not* be done: reading credentials, sending data off the machine, writing outside the project, or doing work unrelated to the plan's opening scope paragraph (`plan.md.erb:60`).

### 6. The plan prompt has no rules section

Every other prompt opens with `## Rules` saying what the agent may write and that it explores read-only (e.g. `explore.md.erb:14-22`, `review.md.erb:10-26`). `plan.md.erb` has none. It never says to write only `PLAN-NNN.md` and the table of contents, never says exploration is read-only, and never mentions fetched pages. The agent runs without a tool restriction (`claude.rb:30-32`), so the prompt is the only limit.

### 7. Contradiction and step order in the plan prompt

- **Contradiction.** Step 1 says read "no file in the folder it does not list" (`plan.md.erb:11-12`) and not the folder's other `ITERATION-*.md` files (line 9). The Notes say "Check sibling files in the folder for precedent before asking a question" (lines 94-95). Those sibling files include iterations and anything not in the table of contents.
- **Order.** Step 3 writes the plan (lines 21-23). Step 4 asks about manual checks "before you ask about committing in step 5" (lines 28-30). Step 5 asks about committing "before you write" the plan (lines 35-36). So the real order is 1, 2, 4, 5, 3, 6, and the model has to work that out from cross-references.
- **Structure source.** "Match the convention already used by `PLAN-*.md` files elsewhere in `<plans_dir>/`" (line 55) points at other folders, while step 1 limits reading to this folder. It also gives a fixed template straight after, so it's unclear which one wins if older plans differ.

### 8. Alternatives to "never make a decision on the user's behalf"

The rule is in `plan.md.erb:16-20` and `92-93`. It is stated as "This is the one rule these instructions exist to enforce." Anthropic notes that newer models over-apply emphatic instructions: "Where you might have said 'CRITICAL: You MUST…', you can use more normal prompting" (same URL). With this rule, that means a flood of questions, including trivial ones. Alternatives that keep the intent (no silent choices):

1. **Recommend and confirm.** Ask every question, but give a recommended answer and its reason with each one. The user can reply "accept all" or change individual answers.
2. **Split decisions by kind.** Always ask about behaviour, scope, public names, data and anything user-visible. For internal details (private method names, spec wording, file placement that follows an existing pattern), follow the codebase's convention, cite the `file:line` it came from, and record it in the Decisions table as `Assumed`. The user can veto it when reading the plan or at `planner review`.
3. **Precedent counts as an answer.** If an earlier plan or findings in the folder, or a clear codebase convention, already settles a question, record it with its source and don't ask. (This fixes part of finding 7 as well.)
4. **Blocking questions first.** Ask the questions that change the plan's shape first, then the detail questions in a second, shorter round, rather than everything at once.

Options 1 and 2 combine well. Each still records every choice in the Decisions table, so nothing is silent.

### 9. Smaller logic slips

- **`explore.md.erb:55`.** "If you have no questions, go straight on to step 5." Step 5 is "Investigate further based on the answers" (line 56), but with no questions there are no answers. `explore_deep.md.erb:138-139` gets the same step right: it skips to Write.
- **`summarise.md.erb:32-35`.** Rule 5 says "Once anything is written, write nothing more," but step 5 (lines 70-72) then updates the table of contents. Read literally, the rule forbids the table of contents update.
- **Findings claim.** `explore.md.erb:7-8` and `explore_deep.md.erb:7-8` say findings "will not be executed". That's literally true, but it hides that later plans build on them (finding 2). As a result, the explore agent has no reason to label quoted outside text in the findings.
- **`run.md.erb:22-24` against `5`.** Rule 4 says stop as soon as a step can't be done as written. Rule 5 says fix failing Verification steps, even by changing specs the plan gives word for word. They only agree if "cannot be done" is read as excluding verification failures, and the prompt never says so.
- **`run.md.erb:59-72`.** Rule 9 refers to "the `commit-message` skill" and its "other rules", but unlike `summarise.md.erb:80-82` it never says to load the skill.
- **`run.md.erb:43-53`.** Rule 7 packs ordering, staging and stop-versus-finish behaviour into one 11-line sentence chain. It's the easiest rule in the file to misread.

### 10. Deep explore spreads its worktree branching around

The "this session cannot use worktrees" case changes rule 1 (`explore_deep.md.erb:18-21`), rule 3 (25-30), step 2 (65-86), step 4 (106-108), step 5 (131-133), the Findings structure (228-231) and a separate section (156-197). Answering "Can this session use git worktrees?" at line 61 has knock-on effects the model has to track in all of those places. A prompt-only fix is to keep the shared steps, then end each branching step with "follow the Worktree path or the No-worktree path", and have each path in its own section with all of its rules together. The `git switch` and commit rules (lines 173-197) are the most error-prone part, so they benefit most from being in one place.

### 11. Spike subagent prompts

`lib/planner/agents/claude_spikes.rb:7-56`. They're clear and short, and both have a data rule for pages and search results (lines 22, 51). Gaps:

- The task message carries "the brief" (lines 8-10, 35-37), which may be PR feedback (finding 2). It isn't marked as data, and neither are repository contents. Both spikes have Bash (lines 31, 59).
- They relay web content in their reports (lines 24-27, 53-55). The main deep-explore prompt doesn't tell the main agent to treat spike reports as data.
- `SPIKE_PROMPT` item 1 says "Never commit it, and do not switch branch" for questions. Item 2 says to switch branch first for approaches. Spike questions run in their own worktree, so the prompt could say what happens to the throwaway code. Low priority.

### 12. Rules without reasons, and emphatic wording

Anthropic: "Providing context or motivation behind your instructions… can give Claude more information about your goals" (same URL, "Add context to improve performance"). It also advises telling Claude what to do rather than what not to do. Examples of unexplained rules that a model might stretch or narrow wrongly:

- "Do not read the folder's other `ITERATION-*.md` files" (`explore.md.erb:27-28`, `plan.md.erb:9`). The reason (later iterations are separate briefs) is never given.
- "Do not read other files in the plan folder… Never use them to inform the review" (`review.md.erb:5-8`). The reason, an independent review, is never given.
- Run rules 2-3 (`run.md.erb:16-21`). The reason, that decisions were already settled with the user, is never given.
- In `plan.md.erb:92-93`, the one rule that does explain itself does so emphatically (finding 8).

Plain reasons also make safety exceptions (finding 5) easier for the model to apply sensibly.

### 13. The same macOS command failures keep coming back

The "Commands that needed help" tables in past plans show the same failures run after run:

- BSD `sed -i` rejected: `202611191027-improve-readme/PLAN-001.md:228`, `202611181357-run-latest-file/PLAN-001.md:256`, `202611121516-update-new-command/PLAN-001.md:172`, `202611141235-longer-unintended-explore-sessions/PLAN-004.md:484`, `PLAN-005.md:292`
- `timeout` not found: `202610291133-git-commit-skill/PLAN-001.md:18`, `202611051233-add-erb-writing-skill/PLAN-001.md:250`, `202611031255-rspec-test-skill/PLAN-002.md:295`
- Chained commands denied: `202611121516-update-new-command/PLAN-001.md:173`
- `cat -A` unsupported: `202610291422-add-explore-task-to-planner/PLAN-002.md:210`

No prompt passes these lessons on. A short environment note in `run.md.erb`, and in `plan.md.erb` for the Verification commands it writes, would stop them repeating: prefer the Edit tool to `sed -i`, no `timeout`, one command per Bash call. That makes runs more reliable.

### 14. Lower priority: table-of-contents example and token estimates

- `toc.md.erb` runs on haiku, non-interactively (`claude.rb:23,62-65`). `_table_of_content.md.erb:41-66` gives eight ordering and status rules but no worked example. A filled-in example would make a small model more reliable.
- Every stats block asks for "Tokens | <best estimate>" (`run.md.erb:114`, `_explore_stats.md.erb:23`, `summarise.md.erb:114`). The model can't see its own token usage, so the number is a guess presented as data. As a prompt-only fix, ask for "unknown" unless the figure is visible to the agent, or drop the row.
