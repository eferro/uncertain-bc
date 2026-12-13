# ADR 0074: Sensitivity ranks only the inputs the expression depends on (amends 0033, 0072)

- Status: Accepted
- Effective date: 2026-12-13
- Deciders: eduardo.ferro
- Amends: [ADR 0033](0033-sensitivity-by-rank-correlation.md), [ADR 0072](0072-system-design-scenarios-and-data-size-constants.md)

## Context

ADR 0033 ranked every uncertain variable of the session, because ubc kept no dependency graph, and postponed a dependency-aware filter "until intermediate variables prove a real nuisance". Issue #49 says they have. In `system-design/twitter`, `--sens media_5y_pb` ranked the intermediate variables `qps` and `peak` second and fourth, above real assumptions such as `media_share`; `peak` does not even feed `media_5y_pb`, it ranked there only because it shares `tweets_per_user`. The tutorial-style guides told readers to skip the derived names by hand, the skill told agents the same, and the scenario testscripts had to pin an assumption instead of the top line.

## Decision

- **An input is a variable whose value drew random samples of its own when it was bound**: a range, a distribution, a list, `--data`, or a `--set` whose expression draws. It counts also when the expression combines other variables, so `requests = users * (50 to 200)` is an input as well as `users`: its own `(50 to 200)` appears nowhere else. A variable computed only from other variables and plain numbers restates its inputs and is not one. The rejected alternative, "an input reads no uncertain variable", would hide that `(50 to 200)` from the ranking altogether.
- **Only the inputs EXPR depends on are ranked**: those it reads, directly or through the variables they were computed from, transitively. A variable outside that set can only correlate with EXPR by chance or through shared inputs, so it is never a real driver.
- **Both are recorded while evaluating, not by reading the source**: every assignment, `--set` and `--data` remembers whether it drew samples and which variables it read, so the dependencies through user functions are exact (a function's body reading a global counts; its parameters are locals, not reads of a global with the same name), and so are those of the shared formulas. `Inspect` returns EXPR's value with its inputs (`domain.Inputs`); the application ranks the uncertain inputs as before, by the absolute coefficient, ties in assignment order, leaving out the variable named exactly EXPR.
- **It is the default of `--sens` and `:sens`, with no flag** to list every variable: the full list was the misleading one, and an intermediate variable can be asked about directly (`--sens media_per_day`). The text layout and the errors are unchanged; "needs other uncertain variables to compare with" now also covers an EXPR that depends on no other input.
- The record follows the latest binding of a name: in the REPL, `x = x * 2` makes `x` a derived variable that reads itself, and the samples of its first range are no longer an input.

## Consequences

- `--sens` lists the assumptions a reader can change: `system-design/twitter` ranks `media_bytes`, `tweets_per_user`, `media_share`, `monthly_users` and `daily_share`; the homelab example no longer lists `homelab` and `power`; the guides drop the advice to skip derived names, and the testscripts can pin the top driver.
- Which variables `--sens` lists changes for models with intermediate variables. The human-readable text output is outside the stability promise (ADR 0062); the changelog says so under "Changed".
- Every assignment records the names it read; the cost is a small map per variable, negligible next to its samples.
- Two inputs that share an upstream input are still both listed; the coefficient still measures association, not the share of variance (ADR 0033).

## Alternatives considered

- **A flag (`--sens-inputs`) and the old list by default:** fully compatible, but leaves the misleading ranking as what users see first.
- **The new default plus a flag for every variable:** more surface for a need nobody has shown; asking `--sens` about an intermediate covers it.
- **A static dependency graph from the source:** would miss `--set`, `--data`, reassignments in the REPL and the dynamic scope of user functions, which evaluation sees for free.
