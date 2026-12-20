# Changelog

All notable changes to `ubc` are documented in this file. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html). Each GitHub release shows the section of its version.

## [Unreleased]

### Changed

- The Claude Code skill needs ubc 1.4.0 or later: it reads scenario amounts by their currency suffix (`_eur`, `_usd`), names amounts in its own models the same way, and quotes results with `--narrow` where lines must stay short.

## [1.4.0] - 2026-12-20

### Added

- `--narrow` fits the output in about 40 columns, for phones and blog posts: every summary drops the 98% interval and the sparkline (`≈ 170   90% [96 … 296]`), and histograms are half as wide ([ADR 0076](https://github.com/eferro/uncertain-bc/blob/main/docs/adr/0076-narrow-output.md)).
- A how-to guide, [Share a result in a post or on a phone](https://eferro.github.io/uncertain-bc/docs/HOWTO/#share-a-result-in-a-post-or-on-a-phone), with `--narrow`.

### Changed

- Every amount a built-in scenario prints names its currency: `total_eur`, `monthly_cost_usd`, `P(total_eur > 50k)`, so a pasted result says whether it is euros or dollars. Seven scenarios whose final question was too long to print as a label now name it (`fix_pays_off = 0.75` instead of `L38: 0.75`). The numbers are unchanged; scripts that read a scenario's result by name need the new names ([ADR 0075](https://github.com/eferro/uncertain-bc/blob/main/docs/adr/0075-amounts-named-with-their-currency.md)).
- The Claude Code skill needs ubc 1.3.0 or later: it writes sizes in `--set` with the shared constants (`--set 'photo_bytes = (0.5 to 3) * MB'`) and reads `--sens` as a ranking of inputs, without skipping derived names by hand.

## [1.3.0] - 2026-12-13

### Changed

- `--sens` and `:sens` rank only the inputs of the expression: the variables it depends on, directly or through others, whose value drew samples of its own (a range, a distribution, a list, `--data`). Variables computed from the inputs, and variables the expression does not use, are no longer listed, so `--sens media_5y_pb --scenario system-design/twitter` shows its five assumptions instead of `qps` and `peak` above them. Models with intermediate variables print a shorter list ([ADR 0074](https://github.com/eferro/uncertain-bc/blob/main/docs/adr/0074-sensitivity-ranks-only-the-inputs.md)).
- With `--scenario`, a `--set` value can use the constants and formulas of the shared file, so an override reads like the line it replaces: `--set 'watched_bytes = (200 to 450) * MB'` instead of `200M to 450M`. It still cannot use the model's own variables ([ADR 0073](https://github.com/eferro/uncertain-bc/blob/main/docs/adr/0073-set-sees-the-shared-formulas.md)).
- The Claude Code skill knows the `system-design` scenarios, the size constants (`KB` … `PB`, write `(0.5 to 3) * MB`) and the system-design formulas, and needs ubc 1.2.0 or later; it offers to install it when an older one is found. It also names the shared cost-of-delay formula correctly, `delay_cost`.

## [1.2.0] - 2026-12-13

### Added

- A `system-design` area in the scenario catalogue: the back-of-the-envelope estimates of Alex Xu's *System Design Interview*, vol. 1, with ranges instead of point values, for a Twitter-like service, a URL shortener, a chat service, video streaming, file storage, a news feed and a rate limiter (`ubc --scenario system-design/twitter`). Each header gives the book's point result next to the range ([ADR 0072](https://github.com/eferro/uncertain-bc/blob/main/docs/adr/0072-system-design-scenarios-and-data-size-constants.md)).
- Data sizes and per-second rates in the shared formulas: the constants `KB`, `MB`, `GB`, `TB`, `PB` (decimal, as cloud bills count them), `bits_per_byte`, `seconds_per_minute`, `seconds_per_calendar_day` and `days_per_year`, and the formulas `avg_qps`, `peak_qps`, `storage_bytes`, `servers`, `cache_bytes`, `keyspace` and `gbps`. `ubc` still has no units: write `(0.5 to 3) * MB`, since `0.5MB` is a syntax error. `ubc --echo --scenario NAME` now starts with eighteen lines of constants.

## [1.1.4] - 2026-12-11

### Fixed

- The `cloud/storage-growth` scenario names its data volume `data_later_tb`, so its first result says it is in terabytes (#47).
- The `engineering/debt-cost` scenario prints `yearly_saving`, the side of its question `P(fix_cost < yearly_saving)` it did not show, so readers no longer compare `fix_cost` with `yearly_cost` (#46).
- A scenario saved with `ubc --scenario-source NAME > mine.ubc` runs with `ubc mine.ubc` (#44). It failed with `unknown function 'loaded_cost'` unless run as `ubc --scenario formulas mine.ubc`; the printed source now copies in, after its header, the shared formulas and constants the scenario uses ([ADR 0071](https://github.com/eferro/uncertain-bc/blob/main/docs/adr/0071-scenario-source-prints-a-self-contained-file.md)).
- `mean`, `median`, `stdev`, `min`, `max` and `p` of an uncertain value print with 3 significant figures, like the summary they come from (#45). `p(weeks, 0.85)` printed `14.87528281`, seven digits of Monte Carlo noise; it now prints `14.9`. Arithmetic on such a statistic stays rounded, `round`, `floor` and `ceil` keep the precision you ask for, and `--json` and `--plain` still print 10 significant figures ([ADR 0070](https://github.com/eferro/uncertain-bc/blob/main/docs/adr/0070-statistics-of-samples-print-rounded.md)).

## [1.1.3] - 2026-11-27

### Changed

- The Claude Code skill warns against putting a shared unknown inside a function that compares options, such as the points of a trade-off curve: each call would draw its own value and the comparison would measure noise.

## [1.1.2] - 2026-11-26

### Added

- A Claude Code skill that lets Claude estimate with `ubc` on its own whenever an answer rests on guessed numbers, and installs `ubc` when it is missing. This repository is its plugin marketplace: `/plugin marketplace add eferro/uncertain-bc`, then `/plugin install ubc@uncertain-bc` ([ADR 0068](https://github.com/eferro/uncertain-bc/blob/main/docs/adr/0068-claude-code-skill-shipped-as-a-plugin.md)).

### Fixed

- `--plain` and `--json` print the same digits on every platform (#43). They printed the full float64, whose last bits depend on the architecture's `math.Exp` and `math.Log`, so Apple silicon and Linux on arm64 printed `66.49795720184639` where amd64 printed `66.4979572018464`. Their numbers now have 10 significant figures, like plain numbers in the normal output: `66.4979572` ([ADR 0069](https://github.com/eferro/uncertain-bc/blob/main/docs/adr/0069-machine-output-rounded-to-ten-significant-figures.md)).

## [1.1.1] - 2026-11-23

### Fixed

- Assigning a comparison of uncertain values keeps its samples (#41). `hit = uniform(0, 1) < 0.1` used to bind the probability `0.1`, so `hit * (50k to 500k)` was a tenth of the impact in every sample and `P(hit * (50k to 500k) > 0)` was `1`; now `hit` is an event, 1 in the samples where the comparison holds and 0 elsewhere, and that probability is about `0.1`. An event still prints as a probability (results, `--echo`, `:vars`, `--json`, `--plain`), so the output of models that do not compute with an assigned comparison is unchanged. The same applies to `--set 'hit=...'`, to `last` after a comparison and to a function whose body is a comparison, which now prints a probability. `--samples-out` writes an event as a `0`/`1` column, `--sens` counts it as a driver, and `--assert hit` checks it like a comparison.

### Added

- Documentation for events that may or may not happen ("if it happens, it costs X"): a section in the modelling guide with a typical mistake, a how-to for risks, incidents and missed dates, and a table in the reference of what a comparison gives in each position.

## [1.1.0] - 2026-11-23

### Added

- Every scenario ends with the output its run command prints, as a comment checked by the test suite, so you can read the answer without running it.
- Conversion constants in the shared formulas (`minutes_per_hour`, `hours_per_day`, `working_days_per_year`, `weeks_per_year`, `months_per_year`…), each saying whether it counts working or calendar time; the scenarios use them instead of magic numbers, and `--set` adapts them. `ubc --echo --scenario NAME` now prints them first.
- A section on units in the modelling guide: `ubc` keeps no units, by decision; name them, keep them consistent and convert with the constants.

### Removed

- The idea of a TUI with sliders is dropped from the roadmap ([ADR 0064](https://github.com/eferro/uncertain-bc/blob/main/docs/adr/0064-no-tui-with-sliders.md)).

## [1.0.0] - 2026-11-23

First stable version: from now on the language, flags, REPL commands, `--json` and `--plain` output, exit codes and scenario names only change in a backwards-incompatible way with a new major version ([ADR 0062](https://github.com/eferro/uncertain-bc/blob/main/docs/adr/0062-version-1-and-its-stability-promise.md)).

### Added

- `--set name=expr` overrides a model's variables from the command line.
- `--assert COND` checks a condition after the run and exits with code 4 when it does not hold, for checks in CI.
- `--data NAME=FILE` sets a variable to the numbers in a file, one per line, resampled like a list literal.
- `--samples-out FILE.csv` exports the raw samples of every variable, for pandas or a spreadsheet.
- `:sens EXPR` and `--sens` rank the variables that drive a result's uncertainty.
- `--interval W` chooses the width of the printed interval.
- Exact `poisson` and `binomial` distributions.
- Every summary shows a nested 98% interval next to the 90% one.
- A scenario catalogue of ready-to-use models for teams, delivery, product, engineering, reliability, cloud costs and risk, with reusable formulas and a source for every assumption. It is built into the binary: `--scenarios` lists it, `--scenario NAME` runs one and `--scenario-source NAME` prints its source.
- A tutorial, a modelling guide, a user reference and how-to guides, whose examples the test suite runs against the binary.
- This changelog.
- A documentation website at <https://eferro.github.io/uncertain-bc/> with the README, the guides, the reference, the scenario catalogue and this changelog, and a search box.

### Changed

- Results are labelled with their variable name or a short form of their expression.
- Narrow intervals keep enough digits to tell their ends apart.
- The README is a short entry point that links to the guides.

### Fixed

- Printed numbers no longer show binary floating-point noise.
- The ends of the 98% interval are rounded outwards, so it always contains the 90% one.
- The REPL handles escape sequences in the Windows console.

## [0.7.2] - 2026-11-21

### Fixed

- The Homebrew cask and the Scoop manifest are published with every release.

## [0.7.1] - 2026-11-21

### Fixed

- Release republished to configure publishing to the Homebrew tap; `ubc` itself is unchanged.

## [0.7.0] - 2026-11-21

### Added

- One-command installers, `install.sh` and `install.ps1`.
- `.deb`, `.rpm` and `.apk` packages with every release.
- A Homebrew cask and a Scoop manifest.
- Install instructions for every platform, with or without Go.

### Fixed

- `ubc --version` reports the module version when installed with `go install`.

## [0.6.0] - 2026-11-21

### Added

- `--echo` prints assignments, and the REPL names them.
- `--hist` draws histograms and `--quantiles` chooses the percentiles printed.
- `--watch` evaluates files again whenever they change.
- `--completion` prints bash, zsh and fish completion scripts.

## [0.5.0] - 2026-11-21

### Added

- Empirical data written as `[v1, v2, ...]`, resampled like a distribution.
- User functions defined with `name(params) = expr`.
- `exponential`, `gamma` and `pert` (Beta-PERT) distributions.

## [0.4.0] - 2026-11-21

### Added

- `--json` describes every result as a JSON object.
- `:plot EXPR FILE` exports a histogram to SVG or PNG.

## [0.3.0] - 2026-11-21

### Added

- An interactive session (REPL) when stdin is a terminal, with line editing and history across sessions.
- `:help`, `:vars`, `:seed`, `:samples`, `:quit`, `:save`, `:load` and `:hist EXPR` in the session.

## [0.2.0] - 2026-11-21

### Added

- Programs of statements with variables and comments, read from repeated `-e` expressions, files and stdin in one session.
- Arithmetic on sample sets: `+ - * / ^`, negation and parentheses.
- `normal`, `lognormal`, `uniform`, `triangular` and `beta` distributions.
- Comparisons and probabilities with `P(...)`.
- `mean`, `median`, `stdev`, `min`, `max`, `p` and per-sample `sqrt`, `exp`, `log`, `log10`, `abs`, `round`, `floor` and `ceil`.
- `pi`, `e`, and `last` for the previous result.
- `k`, `M`, `B`, `T` and `%` suffixes for numbers, and in large summaries.
- A sparkline after every summary, `--ascii` output, `--plain` for the central value only.
- `-n`, `--seed` and `--random` to choose the sample count and the seed.
- `-h`/`--help`.
- Non-finite samples are left out of summaries and counted.

## [0.1.0] - 2026-11-21

### Added

- `ubc -e EXPR` evaluates numbers and `a to b` ranges as Monte Carlo sample sets.
- Syntax errors report their position.
- `ubc --version`, and release binaries for Linux, macOS and Windows.

[Unreleased]: https://github.com/eferro/uncertain-bc/compare/v1.4.0...HEAD
[1.4.0]: https://github.com/eferro/uncertain-bc/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/eferro/uncertain-bc/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/eferro/uncertain-bc/compare/v1.1.4...v1.2.0
[1.1.4]: https://github.com/eferro/uncertain-bc/compare/v1.1.3...v1.1.4
[1.1.3]: https://github.com/eferro/uncertain-bc/compare/v1.1.2...v1.1.3
[1.1.2]: https://github.com/eferro/uncertain-bc/compare/v1.1.1...v1.1.2
[1.1.1]: https://github.com/eferro/uncertain-bc/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/eferro/uncertain-bc/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/eferro/uncertain-bc/compare/v0.7.2...v1.0.0
[0.7.2]: https://github.com/eferro/uncertain-bc/compare/v0.7.1...v0.7.2
[0.7.1]: https://github.com/eferro/uncertain-bc/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/eferro/uncertain-bc/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/eferro/uncertain-bc/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/eferro/uncertain-bc/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/eferro/uncertain-bc/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/eferro/uncertain-bc/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/eferro/uncertain-bc/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/eferro/uncertain-bc/releases/tag/v0.1.0
