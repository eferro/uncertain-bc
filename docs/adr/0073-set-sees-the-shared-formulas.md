# ADR 0073: `--set` sees the shared formulas (amends 0028, 0072)

- Status: Accepted
- Effective date: 2026-12-13
- Deciders: eduardo.ferro
- Amends: [ADR 0028](0028-override-variables-with-set.md), [ADR 0072](0072-system-design-scenarios-and-data-size-constants.md)

## Context

Issue #51: `--set` overrides are evaluated before any program (ADR 0028), so they cannot use the conversion constants of the shared formulas (ADR 0065, ADR 0072). `--set 'video_bytes = (200 to 450) * MB'` fails with `unknown variable 'MB'`, and the override has to be written as `200M to 450M`, unlike the line of the model it replaces. MODELLING, a scenario header and the skill documented the workaround.

The shared formulas also compute constants from other constants (`working_weeks_per_year`, `seconds_per_calendar_day`), and ADR 0065 promises that they follow a `--set` of their parts. So simply evaluating the overrides after the formulas would break that promise: a `--set` of `working_days_per_year` would no longer move `working_weeks_per_year`.

## Decision

- **With `--scenario`, the shared formulas are loaded before each preset** (`--data` and `--set`), in the same session and without printing anything. An override can then use their constants and functions, as computed from the earlier overrides: `--set 'working_days_per_year = 200' --set 'weeks = working_weeks_per_year'` gives 40. The program then runs as before: the formulas again (printed with `--echo`, skipping overridden names, so the derived constants follow the overrides), then the scenario, `-e` and files.
- **An override sees only the shared formulas, not the model.** It is still evaluated before the program, so it does not depend on where the model assigns its names, and the rest of ADR 0028 stands: the model's assignment of an overridden name is skipped.
- Loading the formulas binds their names without listing them, so `--samples-out`, `:vars` and `--sens` list the variables in the same order as before: overrides first, then the program's names in assignment order. The application offers this as `Session.Load`.
- The shared formulas draw no random samples, so loading them more than once leaves the random stream, and every result, unchanged.
- It applies to the formulas built into the binary, which `--scenario NAME` and `--scenario formulas` load. A copy of `scenarios/formulas.ubc` given as a file is a program like any other and is evaluated after the overrides.

## Consequences

- An override reads like the line it replaces: `--set 'watched_bytes = (200 to 450) * MB'`. The caveat leaves MODELLING and the video-streaming header; the skill drops it once a release with this change is its minimum version (ADR 0068).
- An override can still not use the model's own variables; that would make it depend on the model's order (ADR 0028).
- If a set of overrides makes the shared formulas fail to load, the error is reported as the formulas' (`ubc: formulas: line L, col C: message`), as it already was when the program ran them.

## Alternatives considered

- **Evaluate each override where the program assigns its name**, in place of the right-hand side: it would also see the model's variables, but it depends on the model's order, and names the model never assigns would need another rule.
- **Evaluate the overrides once, between the formulas and the scenario:** simpler, but derived constants would ignore an override of their parts (ADR 0065).
- **Load the formulas once before all the overrides:** an override could not use a derived constant as moved by an earlier override.
