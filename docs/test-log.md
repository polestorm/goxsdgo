# Test log

Releases, fuzzing campaigns and runs of the test corpora, one entry per event. Entries are appended, never
corrected. Earlier history (v0.1.0–v0.7.0, every campaign since 2026-11-25) is in [fuzzing.md](fuzzing.md) and
[testing.md](testing.md) (Polish). Fuzzing time is counted in core-hours per fuzzer: on pgx1 (NVIDIA GB10: 10 fast
and 10 slower cores) only the 10 fast cores count, so with P > 10 processes in a campaign a fuzzer gets
wall-clock time × its processes × 10/P.

## v0.7.1 — 2026-12-15

Library code of `6eccbbd` (v0.7.0 with the fix of KI-17); the tag is on the commit that adds this entry and changes
documentation only.

### Fuzzing

Campaign `goxsdgo-c39dcbd` (commit `c39dcbd`, library code identical to `6eccbbd`) on pgx1 (linux/arm64, GB10),
2026-12-14 18:57 – 2026-12-15 09:21 CET, six fuzzers at once, 3 processes each (18 in total), test binaries built
with `-fuzz=Fuzz` (coverage instrumentation; every log starts with "gathering baseline coverage").

| Fuzzer | Package | Wall clock | Processes | Core-hours | Executions | New failing inputs | Result |
|---|---|---|---|---|---|---|---|
| `FuzzValidate` | `xsd` | 14 h 24 min | 3 | 24 | 1,486,445,437 | 0 | ok |
| `FuzzCompile` | `xsd` | 14 h 24 min | 3 | 24 | 1,301,987,392 | 0 | ok |
| `FuzzLexical` | `internal/datatypes` | 14 h 24 min | 3 | 24 | 3,094,610,891 | 0 | ok |
| `FuzzDecimal` | `internal/datatypes` | 14 h 24 min | 3 | 24 | 5,961,105,723 | 0 | ok |
| `FuzzRegexTranslate` | `internal/regex` | 14 h 24 min | 3 | 24 | 3,944,577,650 | 0 | ok |
| `FuzzContentModel` | `internal/schema` | 14 h 24 min | 3 | 24 | 3,727,183,133 | 0 | ok |

Total: 144 core-hours, 19.5 billion executions, no failure. Raw rows: [fuzzing.md](fuzzing.md), section
"Kampania K5 na kandydacie `6eccbbd`".

### Test corpora

| Date | Commit | Corpus | Result |
|---|---|---|---|
| 2026-12-14 | `6eccbbd` | W3C XSD 1.0 test suite (in scope) | 39,369 / 39,439 passed, unchanged; every reported error identical to v0.7.0 (`TestDumpErrors`, SHA-256 `c1abb66c…`, 56,522 lines) |
| 2026-12-14 | `6eccbbd` | MF schemas and documents | 170 / 170 schemas compile; 15 / 15 documents with the expected verdict and errors |
| 2026-12-15 | `c39dcbd` | evidence package (K1–K9) | K1, K2, K4–K9 met, K3 in progress ([evidence.md](evidence.md)) |

Measurements behind these rows: [testing.md](testing.md).
