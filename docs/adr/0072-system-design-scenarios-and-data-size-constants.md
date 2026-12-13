# ADR 0072: System-design scenarios, with data sizes and per-second rates as shared constants (extends 0065)

- Status: Accepted, amended by [ADR 0073](0073-set-sees-the-shared-formulas.md) and [ADR 0074](0074-sensitivity-ranks-only-the-inputs.md)
- Effective date: 2026-12-13
- Deciders: eduardo.ferro
- Complements: [ADR 0043](0043-reusable-formulas-for-the-scenarios.md), [ADR 0048](0048-reliability-scenarios.md), [ADR 0065](0065-no-units-in-the-language.md)

## Context

Back-of-the-envelope estimation is the classic exercise of system design interviews: Alex Xu's *System Design Interview*, vol. 1 (2020), works out the requests per second, storage and bandwidth of a Twitter-like service, a URL shortener, a video platform or a file store with single point values (300M users, 50% daily, 1 MB of media) and gets a single number (55 PB in five years). Those numbers rest on guesses, which is what `ubc` is for, and the catalogue had no area for them.

These estimates move between bytes, kilobytes and petabytes, and between days and seconds. ADR 0065 keeps units out of the language and gives the scenarios named conversion constants instead, but only for time in hours, days, weeks and months. Writing sizes as suffixes (`1MB`) is not an option: `B` is already the billion suffix, so `1MB` would be ambiguous even if units existed, and `0.5MB` is today a syntax error (`unexpected 'MB'`).

## Decision

- **Data sizes and seconds join the conversion constants** of `scenarios/formulas.ubc` (ADR 0065 stands; this extends its list):
  - `KB = 1e3`, `MB = 1e6`, `GB = 1e9`, `TB = 1e12`, `PB = 1e15`: decimal, as cloud providers bill and disks are sold, not binary (a GiB is 2^30). They are names to multiply by, `(0.5 to 3) * MB` or `0.5 * MB to 3 * MB`, not suffixes; the ends of a range stay plain numbers.
  - `bits_per_byte = 8`, for network rates.
  - `seconds_per_minute = 60` and `seconds_per_calendar_day`, computed as `seconds_per_minute * minutes_per_hour * hours_per_calendar_day` (86400). A rate per second counts calendar time, so the name carries the calendar qualifier as `hours_per_calendar_day` does, and it is computed like `working_weeks_per_year`, so it follows a `--set` of its parts.
  - `days_per_year = 365`, calendar: retention and growth over years count every day. It has no qualifier because the calendar year is the usual meaning of "days a year" in these estimates, as with `weeks_per_year`; the working year keeps its name, `working_days_per_year`.
- **System-design formulas** join the shared file, in their own section, each with the comment that says where it comes from: `avg_qps(users, actions_per_day)`, `peak_qps(average, peak_factor)`, `storage_bytes(items_per_day, bytes_per_item, days, replicas)`, `servers(peak, per_server, utilisation, spare)` (whole servers at a target utilisation, plus spares, as N+1 in ADR 0048), `cache_bytes(reads_per_day, hot_share, bytes_per_item)` (the 80/20 rule), `keyspace(alphabet, length)` and `gbps(bytes_per_day)`. `reliability/capacity` computed `servers` inline and now calls it; its output is unchanged. The storage formula is `storage_bytes`, not `storage`, because `--scenario-source` copies in every shared definition whose name a scenario uses (ADR 0071), and `cloud/observability` has a variable called `storage`.
- **A `system-design` area** of seven scenarios replicates Xu's estimates with ranges: `twitter` (chapter 2), `url-shortener` (chapter 8), `chat` (chapter 12), `video-streaming` (chapter 14), `file-storage` (chapter 15), `news-feed` (chapter 11) and `rate-limiter` (chapter 4). Each header cites the chapter and the book's point result, every assumption says what value the book takes or where its range comes from, and each ends with one probability question, as in the rest of the catalogue. Each has a testscript like the other areas (ADR 0044) that pins its `--set` answer and one `--sens` driver. The catalogue index names the section "System design": the test helper that maps an area to its heading spells the hyphen as a space.

## Consequences

- Readers can rerun the interview estimates with their own ranges and see, for example, that the book's 150k dollars a day of CDN for a video platform needs every view to stream the whole video, or that keeping three copies triples five years of media.
- `ubc --echo --scenario NAME` starts with eighteen lines of constants instead of nine; the how-to that shows it says so.
- A model that loads the formulas and assigns `GB` or `TB` itself replaces the shared value for the rest of the run, like any reassignment (ADR 0065).
- `--set` is evaluated before the shared formulas load, so a size there is written as a plain number (`--set 'watched_bytes = 200M to 450M'`), not with `* MB`; the scenario header that changes a size says so.
- `--sens` on a result lists the intermediate variables of the calculation as well as the assumptions, as it does everywhere; the testscripts pin an assumption as the driver.

## Alternatives considered

- **Byte suffixes in the lexer (`1MB`, `2GiB`):** rejected by ADR 0065; `B` already means a billion.
- **Binary sizes (`GB = 2^30`):** what operating systems print, but not what cloud bills or disk vendors use, and the 7% difference is far below the uncertainty of these estimates.
- **`days_per_year = 360`, from `months_per_year * days_per_month`:** consistent with the 30-day month of a bill, but the book and most retention policies count 365 days.
- **A separate formulas file for system design:** keeps the shared file shorter, but readers would have to know which file to load (ADR 0043).
