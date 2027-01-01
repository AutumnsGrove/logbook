---
name: weighting-bench
description: Run, score and hill-climb a Logbook weighting prompt against the synthetic benchmark with a chosen model, prompt, split and repeat count. Use when asked to benchmark a weighting prompt or model, compare prompt candidates, inspect weighting failures, continue the weighting hill climb, or promote a winning prompt.
license: MIT
metadata:
  author: AutumnsGrove
  version: "1.0.0"
---

# Weighting benchmark

Run the real decision model through Nova against the made-up cases in `bench/weighting/cases.json`, then judge the weighting prompt on numbers instead of vibes. Read `AGENTS.md` first for this repo's git and review rules. The reference is `docs/BENCH.md`; the score history is `bench/weighting/RESULTS.md`.

## Inputs

The user may give these; fill the gaps from the repo or ask only when a choice matters.

- `model`: an OpenRouter decision model id, such as `typesafe/jev-1.16`. When omitted, the bench uses `LOGBOOK_DECISION_MODEL` from the environment or `.env`, then its built-in default. Pass `-model <id>` when the user asks for a specific model.
- `prompt`: `production` (omit `-prompt`), or a candidate file `bench/weighting/prompts/<name>.json` (`-prompt <path>`).
- `split`: `all` by default. `dev` is fine for a quick look, but read both splits before deciding anything.
- `repeat`: `3` by default. Raise to `5` for borderline comparisons.
- `out`: a path under the gitignored `bench/weighting/results/`, named for prompt and model, such as `bench/weighting/results/v4-jev-1.16.json`.

## Before running

- **The key stays out of the transcript.** The bench reads `LOGBOOK_MODEL_KEY` from the environment, or from `.env` when the environment is empty. Never print, echo, paste or commit the value; never put it on a command line. At most check that a non-empty line exists with `grep -c '^LOGBOOK_MODEL_KEY=.' .env`. If it is missing, ask the user to add it with the usual secret workflow instead of pasting it in chat.
- **This is not CI.** Each full 93-case, 3-repeat run takes seconds and costs about $0.005 to $0.01. Never add the live run to a test or workflow.
- **Leave history alone.** Do not edit existing candidate prompt files, and do not edit case labels to fit a model. If a label is genuinely wrong against the rubric in `docs/BENCH.md`, fix it in a separate commit with the reason, say scores are not comparable across the change, and rebaseline production.

## Steps

### 1. Read the state

Read `docs/BENCH.md`, `bench/weighting/RESULTS.md` and the top of `bench/weighting/cases.json`. Note the production prompt name (currently `v4`), the case counts, and the last recorded scores for the model you are using.

**Success criteria**: you can name the production prompt and its last dev and holdout scores, and the exact bench command you will run.

### 2. Run the baseline

Run production (or the requested prompt) on all splits with repeats:

    go run ./tools/bench -model "<model>" -repeat 3 -concurrency 6 -out bench/weighting/results/<prompt>-<model>.json

Add `-prompt bench/weighting/prompts/<name>.json` for a candidate, or `-env <path>` if the key lives in another file. Omit `-model` to use the configured default.

Read the summary lines: all, dev and holdout weight accuracy and MAE, severe rate, ask accuracy/precision/recall/Brier, repeat stability, cost, best dev cut, and the failure list.

**Success criteria**: a saved result JSON exists under `bench/weighting/results/`, and you have written down the model that actually answered (it can be a dated variant) plus all-splits, dev and holdout numbers.

### 3. Diagnose the failures

Group failures into patterns, not one-offs. Read each failed case's text and `because`. Examples of useful patterns: quick chores scored medium, hard deadlines scored medium, vague goals scored heavy, a person's own earlier weights ignored, or effort tasks over-asked. Say which cases support each pattern.

**Success criteria**: two to five ranked hypotheses, each tied to specific case ids, and a note of any label that looks genuinely wrong against the rubric.

### 4. Write and score one candidate

Copy the current prompt to a new `bench/weighting/prompts/<new-name>.json` with a new lowercase `name` that matches the file. Use `go run ./tools/bench -print-prompt` to see production as JSON. Change one idea at a time (ask instructions, weight instructions, or level wording). Never overwrite an old candidate file.

Score it with the same model, split and repeat, saving to its own result file:

    go run ./tools/bench -model "<model>" -prompt bench/weighting/prompts/<new-name>.json -repeat 3 -concurrency 6 -out bench/weighting/results/<new-name>-<model>.json

**Success criteria**: a new prompt file with one deliberate change, and a result JSON for it.

### 5. Compare and decide

Compare dev and holdout separately against production and the baseline. Read the saved JSON summaries when you need exact numbers. Holdout has 29 cases, so one case is 3.4 points: differences under about two cases are noise. Check repeat stability, and check severe errors, ask recall and Brier, not accuracy alone.

Keep a candidate only when both dev and holdout improve on production, or holdout holds and dev improves with no new severe errors and no lost ask recall. If it is borderline, raise `-repeat` to 5 and rerun both prompts. Drop anything that wins dev by losing holdout. Never tune against holdout case by case.

**Success criteria**: a clear keep or drop with dev and holdout numbers, and a one-line reason for the outcome.

### 6. Record and, only if asked, promote

- Add a row to `bench/weighting/RESULTS.md` for every scored candidate: prompt name, model, case count, repeat count, dev and holdout weight and ask scores, cost and outcome. Keep raw JSON in the gitignored `bench/weighting/results/`; never commit raw results.
- Keep candidate prompt JSON files in `bench/weighting/prompts/` so the climb is reproducible.
- If the user asked to promote the winner and the rule above passed:
  1. Copy the winning wording into `assist.DefaultPrompt` in `internal/assist/prompt.go`, keeping the same `name`. A test checks the code matches `bench/weighting/prompts/<name>.json`.
  2. Run `go test ./internal/assist ./internal/weightbench`, then follow `docs/WORKFLOW.md`: branch off `main` or use its own slice, `go run ./tools/task check`, commit as whoever is driving with no Co-Authored-By, push, open a pull request, subscribe, and merge only after her yes. Do not push while pi-review is reading a pull request.
  3. Update the outcome in `RESULTS.md` and append a decision to `docs/DECISIONS.md` with who made it.

**Success criteria**: `RESULTS.md` matches the runs, tests pass, and production changed only with the user's approval and the full repo workflow followed.
