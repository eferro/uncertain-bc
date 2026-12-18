# ADR 0076: Narrow output with `--narrow`

- Status: Accepted
- Effective date: 2026-12-18
- Deciders: eduardo.ferro
- Complements: [ADR 0006](0006-bc-like-cli-with-honest-summary-output.md), [ADR 0034](0034-configurable-interval-width.md), [ADR 0040](0040-nested-98-percent-interval.md)

## Context

Issue #50: a result line, `≈ 38.1k   90% [15.7k … 91.9k]   98% [10k … 140k]   ▄▇█▇▆▄▄▃▂▂▂▂▁▁▁▁`, is about 65 columns before its label, and 85 with a long name such as `cost_per_customer_usd`. It wraps on a phone and in the narrow code blocks of a blog post, where ubc's output is often shown. The histogram of `--hist` is about 60 columns. The open questions were the surface (one flag or separate switches for each part) and what it reaches.

## Decision

- **One flag, `--narrow`**, that fits the output in about 40 columns. A reader who wants the output to fit does not have to know which parts to drop; separate switches (`--no-tails`, `--no-sparkline`) were rejected as more surface for the same need.
- **It leaves out the 98% interval and the sparkline**: a summary is `≈ MEDIAN   90% [P5 … P95]`, the inner interval following `--interval` (ADR 0034); with `--quantiles`, the median and the listed percentiles without the sparkline. The median and the inner interval are what a reader needs first; the tails and the shape are the extras.
- **It reaches every summary**, because they share one formatting path: results, assignments in the REPL and with `--echo`, `:vars` and failed assertions. The histogram of `--hist` and `:hist` draws its fullest bar 25 cells long instead of 50. In the REPL it is set when it starts, like `--ascii` and `--interval`; there is no `:narrow` command.
- Plain numbers, estimates and probabilities are already short and print as always; `:plot` images are not text and do not change.
- **With `--json` or `--plain` it is a usage error** (exit 2), as `--hist` is: those outputs have no summary line to narrow.

## Consequences

- `ubc --narrow` output can be pasted into a post or read on a phone without wrapping, as long as the label is short; a long variable name still adds its length.
- The flag is a new capability, so it ships in a minor version (ADR 0062); the default output does not change.
- The 98% interval and the shape are gone from narrow output, so a heavy tail is less visible; `--hist` still shows it, half as wide.

## Alternatives considered

- **Separate switches for each part:** finer control, but two flags to learn and document for one need.
- **Detecting the terminal width:** automatic, but output would change between a terminal and a pipe, against the reproducible output of ADR 0005, and a blog post is written from a wide terminal.
- **A `:narrow` command in the REPL:** more surface; no other output flag has a REPL toggle.
