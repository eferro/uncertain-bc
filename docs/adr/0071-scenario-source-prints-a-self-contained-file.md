# ADR 0071: `--scenario-source` prints a file that runs on its own (amends 0054)

- Status: Accepted
- Effective date: 2026-12-11
- Deciders: eduardo.ferro
- Amends: [ADR 0054](0054-scenarios-built-into-the-binary.md)

## Context

ADR 0054 made `--scenario-source NAME` print the embedded file unchanged, to be run as `ubc --scenario formulas mine.ubc`. A reader following a blog post did the natural thing, `ubc --scenario-source engineering/debt-cost > mine.ubc` and `ubc mine.ubc`, and got `unknown function 'loaded_cost'` (#44). Most scenarios call a shared formula or a conversion constant (ADR 0043, ADR 0065), so most copies fail that way, and the error does not say what is missing.

## Decision

- `--scenario-source NAME` prints a **self-contained** copy: after the scenario's header comment and a blank line come a two-line comment (`# Shared formulas used below, copied from \`ubc --scenario-source formulas\`` / `# so that this file runs on its own.`), every definition of `formulas.ubc` the scenario uses, then a blank line and the rest of the scenario. The embedded files do not change.
- A definition is used when its name appears in the scenario or in another used definition. The names come from the language's own lexer (`domain.Names`), so comments and number suffixes never count. `formulas.ubc` defines a name before using it, so one backwards pass over it finds the transitive uses; the copy keeps its order.
- Each copied definition keeps the comment paragraph right above it in `formulas.ubc`, so a copied formula still explains itself and names its source; constants keep their line comments.
- A scenario that uses no shared name, and `formulas` itself, print unchanged.
- The copy runs with `ubc mine.ubc`, and still with `ubc --scenario formulas mine.ubc`, because assigning a constant or defining a function again with the same body changes nothing. A test runs every scenario's copy alone and compares its output with `--scenario NAME`, ignoring `L<n>:` labels, which number the lines of the file that runs.

## Consequences

- The command readers try first works, and the copy shows the formulas it depends on next to the code that calls them, ready to edit.
- A copy no longer follows later fixes to `formulas.ubc`; it never did once saved, but now the formulas are frozen in it too.
- A copy is a few lines longer, typically a handful of constants and one or two formulas.
- `L<n>:` labels in a copy differ from the built-in run's, since the copy has more lines above them.

## Alternatives considered

- **Load the shared formulas before every file:** no copy needed, but every model would see the catalogue's names, `--echo` would start with nine constants for everyone, and a model's behaviour would depend on a hidden file; it contradicts ADR 0043's choice to keep the formulas visible and editable.
- **Print the whole `formulas.ubc` before the scenario:** simpler, but some 100 lines of unrelated formulas would bury the scenario.
- **An `import` statement in the language:** rejected in ADR 0043 as a language change larger than the problem.
- **A better error message that suggests `--scenario formulas`:** keeps the two-step command readers miss.
