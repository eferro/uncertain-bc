# ADR 0075: Scenario amounts named with their currency (amends 0055)

- Status: Accepted
- Effective date: 2026-12-14
- Deciders: eduardo.ferro
- Amends: [ADR 0055](0055-catalogue-index-by-area-and-sources.md)

## Context

Issue #48: a reader who ran scenarios from several areas, following a blog post, was surprised that amounts switch between euros and dollars. The mix is deliberate: cloud prices are published in dollars (ADR 0049), and the index opens with a currency note (ADR 0055). But the output never says which currency a number is in, and readers of a post or of a terminal do not see the index.

ADR 0065 already says where a unit lives when the language has none: in the name (`cost_eur_month`, `delay_weeks`).

## Decision

- **Every amount a scenario prints carries its currency at the end of its name**: `_eur` in the euro areas, `_usd` in `cloud` and `system-design`. `team/replace-a-person` prints `total_eur` and `P(total_eur > 50k)`, `cloud/llm-cost` prints `monthly_cost_usd`. The assumptions and the intermediate amounts keep their names; their comments and the header already say the currency, and shorter names keep the `--set` lines short.
- Only the names change: every number, and the currency of every area, stays as it is (ADR 0049 and 0055 stand). Results that are not amounts (shares, ratios, CD3 scores, hours, weeks, sizes) keep their names.
- **A question too long to read as a label is named.** The longer names pushed five final `P(...)` comparisons over the 30 characters of a label (ADR 0053), so they would print as `L38: 0.75`; `product/cd3` and `reliability/error-budget` already did. Each of these seven scenarios now assigns its comparison to a name that says what it asks, at the end of the calculation (`fix_pays_off = fix_cost_eur < yearly_saving_eur`), and prints that name in the result (`fix_pays_off = 0.75`, an event shown as its probability, ADR 0066). The catalogue test fails when a scenario's output holds an `L<n>:` label.
- The template in `scenarios/README.md` asks for both, and its index note says that printed amounts carry their currency.

## Consequences

- Each line of a scenario's output says its currency, wherever it is pasted.
- The result names of 33 scenarios change, so do the commands in their headers (`--sens total_eur`), their output blocks, their testscripts and the guides that show them. Variable names inside a scenario are not part of the stability promise (ADR 0062), so this is a minor change, listed in the changelog.
- There is no automatic check that an amount carries its currency; it is a rule of the template, like the comments on assumptions before ADR 0055 made them a test.

## Alternatives considered

- **Every money variable with its currency, inputs included:** consistent, but much more churn, and the `--set` lines in every header grow for no gain: the input's comment already says the currency.
- **One currency for the whole catalogue:** reopens ADR 0049, changes ranges taken from sources in their own currency, and the output still would not say which one it is.
- **The currency only in the question:** `--scenarios` and the header would say it, the output would not.
- **A longer label limit instead of naming the questions:** changes every user's output, and widens lines that issue #50 wants narrower.
