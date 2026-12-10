# ADR 0070: Statistics of samples are estimates, printed with 3 significant figures (amends 0006)

- Status: Accepted
- Effective date: 2026-12-11
- Deciders: eduardo.ferro

## Context

A reader following a blog post ran `ubc -e 'weeks = (40 to 60) / (3 to 6); weeks; P(weeks <= 12); p(weeks, 0.85)'` and got `p(weeks, 0.85) = 14.87528281` under a summary rounded to `≈ 11.5   90% [7.82 … 17.2]` (#45). `mean`, `median`, `stdev`, `min`, `max` and `p` of an uncertain value returned a Scalar, and a Scalar prints with up to 10 significant figures, so the one number read from the samples showed seven digits of Monte Carlo noise. That breaks the vision's honest output ("never print `96.98057045115692` for a guess") and ADR 0006, which rounds sample-based numbers to 3 significant figures. A plain number typed or computed exactly, such as `1 / 3` or `pi`, should keep its digits.

## Decision

- A new value kind, **Estimate**: a plain number read from the samples of a SampleSet or an Event by `mean`, `median`, `stdev`, `min`, `max` (one argument) or `p`. On a plain number those functions stay the identity and return it unchanged.
- An Estimate **computes like a Scalar** everywhere (arithmetic, comparisons, function arguments, `--set`, `--assert`). Arithmetic and element-wise functions that involve an Estimate and no samples give an Estimate, so `p(x, 0.9) * 7` is still rounded. `round`, `floor` and `ceil` give a Scalar back: rounding is the user choosing the precision, so `round(p(x, 0.9) * 100) / 100` prints its two decimals.
- The default output prints an Estimate like a SampleSet number: 3 significant figures, suffixes from 10k up (`19.8`, `265k`), with no `≈`, like a probability.
- `--json` (`"kind":"scalar"`) and `--plain` are unchanged: 10 significant figures (ADR 0069). The JSON kind does not change, so scripts keep working (ADR 0062).

## Consequences

- Every printed statistic is as honest as the summary above it; guides, scenarios and the tutorial show `30.9` instead of `30.87175467`.
- Text output of models that print statistics changes; the human layout is outside the stability promise (ADR 0062), the JSON is not touched.
- A user who wants more digits rounds explicitly or uses `--plain`/`--json`.
- The domain gains a fourth value kind; it is a float64 like Scalar and Probability, so the change is a few cases in the arithmetic and the formatter.

## Alternatives considered

- **Round every plain number to 3 figures:** simpler, but `1 / 3`, `pi` and exact conversions would lose digits they really have.
- **Statistics return a one-sample SampleSet or a constant SampleSet:** a constant set already prints as a plain number with 10 figures, and it would make statistics behave like samples in arithmetic.
- **Only the statistic itself is an Estimate, arithmetic gives a Scalar:** `p(x, 0.85) * 7` would print the noise again.
