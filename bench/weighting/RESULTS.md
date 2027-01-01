# Weighting benchmark results

Model: `typesafe/jev-1.16` (server answered `typesafe/jev-1.16-20261216`). Run on 2027-01-01 with
93 cases (64 dev, 29 holdout), 3 repeats each, ZDR on, concurrency 6. Every row used:

    go run ./tools/bench -prompt bench/weighting/prompts/<name>.json -repeat 3 -concurrency 6

Weight is exact accuracy; the number in brackets is mean absolute error on the 1 to 3 scale. Ask
accuracy is at the production cut of 0.6. Severe errors were 0.0% on every row.

| Prompt | Dev weight | Holdout weight | Dev ask | Holdout ask | Cost | Outcome |
|---|---|---|---|---|---|---|
| `v0` (old production) | 72.9% (0.27) | 73.6% (0.26) | 92.7% | 95.4% | $0.00488 | baseline |
| `v1` | 81.2% (0.19) | 81.6% (0.18) | 92.2% | 100.0% | $0.00624 | kept as a candidate; superseded |
| `v2` | 90.6% (0.09) | 79.3% (0.21) | 97.9% | 100.0% | $0.00747 | tied v4 on weight; quoted two dev case texts in its ask instructions, so not promoted |
| `v3` | 90.1% (0.10) | 79.3% (0.21) | 93.2% | 96.6% | $0.00700 | dropped: ask got worse without a weight gain |
| `v4` | 90.6% (0.09) | 79.3% (0.21) | 96.9% | 100.0% | $0.00743 | **promoted to production on 2027-01-01** |

All-splits numbers for `v4`: weight 87.1% (MAE 0.13, severe 0.0%), ask 97.8% with precision 0.95,
recall 0.95, Brier 0.037; repeat stability 98% on weight and 100% on ask. Its best dev cut was 0.60
(ask accuracy 96.9%), the same as production's cut.

What changed from `v0` to `v1` was mainly spelling out the rubric: urgent or costly deadlines are
heavy even when they are a single quick errand, and asking is for vague or big multi-step tasks
rather than effort. `v1` to `v4` clarified the difference between a five-minute chore (light) and
real effort (medium), and that the person's own earlier weights override the model's instinct for
similar tasks.

Known remaining misses on `v4` are mostly borderline light/medium effort calls (bed sheets, taking
paint tins to the tip, shredding statements, vacuum filter, dry cleaning), a few hard deadlines
still read as medium (water bill today, signed contract by Friday), and two big jobs read as medium
weight. Ask misses are the tax return (should ask) and updating a CV (should not ask).

Holdout has 29 cases, so one case moves weight accuracy by 3.4 points. Treat differences smaller
than that as noise, and rebaseline production whenever `cases.json` changes.
