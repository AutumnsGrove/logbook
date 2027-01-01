# The weighting benchmark

Weighting is a judgement: is this thing light, medium or heavy, and would one follow-up question
help? There is no single right wording, so a prompt is scored against a fixed set of made-up to-dos
and only promoted when the score improves on both the dev and holdout splits.

The pieces:

| Where | What |
|---|---|
| `bench/weighting/cases.json` | the cases, with the expected answer and a reason for each |
| `bench/weighting/prompts/` | candidate prompts as JSON, one file per wording |
| `bench/weighting/RESULTS.md` | the record of every run and which wording production uses |
| `internal/weightbench` | case loading, validation, scoring and the concurrent runner |
| `tools/bench` | the command that calls the real decision model through Nova |

## The rubric

The app sends three things to the decision model: `weight` on a three-level scale, and
`needs_questions` as a yes/no question.

- **light:** quick or easy, and nothing happens if it waits.
- **medium:** takes some effort, or has a date that matters a little.
- **heavy:** urgent, costly to miss, or a big job.
- **needs_questions:** true when the task is vague about what to do or where to start, or is a big
  multi-step job that a short question could help with. False for a clear, single task, even when it
  is important or takes effort.

Each case has:

| Field | Meaning |
|---|---|
| `id` | unique name, used in failure lines |
| `split` | `dev` or `holdout` |
| `today` | the day the model is told it is, `YYYY-MM-DD` |
| `text` | what the person typed |
| `weight` | expected 1 (light), 2 (medium) or 3 (heavy) |
| `needs_questions` | expected true or false |
| `because` | the reason for the label, so it can be argued with |
| `examples` | optional weights this person chose before, which tests personalisation |

Cases are synthetic. Never put a real personal task in the file. The database has 93 cases today
(64 dev, 29 holdout), with every weight and both ask answers present in each split.

## What a run reports

| Score | Meaning |
|---|---|
| weight accuracy | share of runs whose rounded weight matches |
| weight MAE | mean distance on the 1 to 3 scale; 0.13 means mostly one step off rarely |
| severe | share of runs that call heavy light or light heavy; should stay 0 |
| confusion | 3x3 table of expected against got, in the saved JSON |
| ask accuracy | share of runs that ask or do not ask correctly at the production cut (0.6) |
| ask precision, recall | of the times it asks, how many were wanted; of the wanted asks, how many it caught |
| ask Brier | mean squared error of the raw probability; lower is better and rewards good ordering |
| stability | share of cases whose repeats gave the same answer |
| threshold sweep | accuracy, precision and recall at every cut from 0.05 to 0.95 |
| best cut on dev | the most accurate cut on dev, shown to explain calibration; it does not change production |

The runner saves the full result JSON with `-out`, including every prediction and the cases.

## Running it

`LOGBOOK_MODEL_KEY` must be in the environment or in `.env` (mode 600, never committed). The runner
reads `.env` only when the environment is empty and never prints the value. Other variables work as
they do in the app: `LOGBOOK_MODEL_URL`, `LOGBOOK_MODEL_ZDR`, `LOGBOOK_DECISION_MODEL`.

    go run ./tools/bench                                  # production prompt, all splits, 3 repeats
    go run ./tools/bench -prompt bench/weighting/prompts/v4.json
    go run ./tools/bench -split dev -repeat 3
    go run ./tools/bench -print-prompt                    # print the current production prompt JSON
    go run ./tools/bench -out bench/weighting/results/v4.json

A full 93-case, 3-repeat run takes seconds and costs about $0.005 to $0.008 on the current decision
model. It is never part of CI. The scoring and loader tests are:

    go test ./internal/weightbench ./internal/assist

`bench/weighting/results/` is gitignored. Keep the numbers that matter in `RESULTS.md`.

## The hill-climb loop

1. **Baseline production.** Run all splits with `-repeat 3` and write the numbers down.
2. **Read the failures.** Each failed case prints the text, the expected answer, the got weights
   across repeats, the ask probabilities and the reason. Look for a pattern (for example, deadlines
   scored medium, or effort tasks scored light), not one-off oddities.
3. **Change one idea at a time.** Copy the current prompt into a new file
   `bench/weighting/prompts/<name>.json`, give it that `name`, and edit it. Leave old candidate files
   alone so the history stays readable.
4. **Rerun all splits.** Compare dev and holdout separately. Holdout has 29 cases, so one case is
   3.4 points: small differences are noise. Use repeat 3 or more and look at stability.
5. **Decide.** Keep a candidate only when both dev and holdout improve on the production prompt, or
   when holdout holds and dev improves without new severe errors or lost ask recall. Never keep a
   wording that wins dev by losing holdout.
6. **Promote.** Put the winning wording into `assist.DefaultPrompt` in
   `internal/assist/prompt.go`, keeping the same `name`, run `go test ./internal/assist` (it checks
   that the code and the prompt file match), and add a row to `RESULTS.md`.
7. **Do not edit labels to fit a model.** If a label really is wrong against the rubric, fix it in
   its own commit with the reason; scores before and after that change are not comparable, so note
   it and rebaseline production.

When the case set changes, row scores are not comparable with older rows. Record the case count in
the table.

## Bringing another agent

Point it at `.agents/skills/weighting-bench/SKILL.md` (Claude Code finds the same skill through
`.claude/skills/weighting-bench/SKILL.md`). The skill covers the inputs, key handling, the numbered
steps, keep or drop rule, and promotion. Give it the model id and prompt file to start from when
they differ from production.

## Adding cases or another prompt

- Cases: add to `bench/weighting/cases.json` and run `go test ./internal/weightbench`. It checks
  shape, unique ids, reasons, minimum sizes and balance in both splits. Keep `because` short and
  concrete. Changing the case set means rebaselining production.
- Prompt variants: `internal/assist/prompt.go` holds only the production prompt and the request
  builder. Candidate wording is data in `bench/weighting/prompts/`, loaded with `-prompt`.
- This harness covers the weighting decision only. The interview model has its own wording and can
  get the same treatment later if it needs one.
