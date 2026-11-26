# outbound-funnel-metrics

A zero-dependency Go command-line tool that turns stage counts for each outbound campaign into **conversion rates between every stage**,
from signals in to meetings out. Nothing to connect: export six counts per campaign from your tools into a CSV and run it.

```bash
go build -o outbound-funnel-metrics .
./outbound-funnel-metrics examples/funnel.csv
./outbound-funnel-metrics --json examples/funnel.csv
```

The CSV needs a `campaign` column plus these six counts (column order does not matter): `signals, leads, contacted, replies, positive_replies, meetings`.

## Example (live run, 27 Nov 2026, `examples/funnel.csv`: fictional counts)

```
campaign                      to leads        to contacted          to replies to positive_replies         to meetings signals to meetings
example-hiring-signal               30.0%               83.3%               12.0%               41.7%               60.0%                0.8%
example-funding-signal               32.0%               75.0%               10.0%               33.3%               50.0%                0.4%
example-empty                      n/a                 n/a                 n/a                 n/a                 n/a                 n/a
TOTAL                            30.8%               80.0%               11.3%               38.9%               57.1%                0.6%
```

Each rate is the count at that stage divided by the count at the stage before it. `signals to meetings` is the end-to-end rate.
A zero denominator prints `n/a` instead of a misleading 0%. The `TOTAL` row sums the counts first and then divides, so it is not an average of the rows.

## Checks

If a later stage is larger than the one before it (for example more leads than signals), the tool prints a warning on stderr and exits 1:
that is usually a definition problem (two tools counting different things) rather than a result. Bad input (a missing column, a negative or non-numeric count) exits 2.

## Read this alongside

The OneGTMLab write-up of the system these stages come from, signals in and meetings out, is here: [The Signal-Based Outbound System](https://www.onegtmlab.dev/gtm-stack).
Glossary background: [conversion rate](https://www.onegtmlab.dev/glossary/conversion-rate),
[sales pipeline](https://www.onegtmlab.dev/glossary/sales-pipeline) and [speed to lead](https://www.onegtmlab.dev/glossary/speed-to-lead).

## Test

```bash
go test ./...
```

## Licence

MIT. Made by [OneGTMLab](https://www.onegtmlab.dev), GTM engineering for B2B teams.
