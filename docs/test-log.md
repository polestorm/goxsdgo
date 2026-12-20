# Test log

Releases, fuzzing campaigns and runs of the test corpora, one entry per event. Entries are appended, never
corrected. Earlier history (v0.1.0–v0.7.0, every campaign since 2026-11-25) is in [fuzzing.md](fuzzing.md) and
[testing.md](testing.md) (Polish). Fuzzing time is counted in core-hours per fuzzer: on pgx1 (NVIDIA GB10: 10 fast
and 10 slower cores) only the 10 fast cores count, so with P > 10 processes in a campaign a fuzzer gets
wall-clock time × its processes × 10/P.

## Unreleased (XSD 1.1 mode, stage 11.6)

### Fuzzing

Campaign `goxsdgo-6d09d6c` (commit `6d09d6c`, the first commit with the 1.1 core fuzzers) on pgx2 (linux/arm64,
GB10), started 2026-12-17 09:33 CET, two fuzzers at once, 9 processes each (18 in total), planned 24 core-hours
per fuzzer, test binaries built with `-fuzz=Fuzz` (every log starts with "gathering baseline coverage"). Both
fuzzers stopped early on a failing input.

| Fuzzer | Package | Wall clock | Processes | Core-hours | Executions | New inputs | Result |
|---|---|---|---|---|---|---|---|
| `FuzzValidateV11` | `xsd` | 50 min 16 s | 9 | 4.2 | 249,904,047 | 1,447 | failure: input over 10 s (`664663fb49636d76`) |
| `FuzzCompileV11` | `xsd` | 1 h 20 min 34 s | 9 | 6.7 | 284,036,500 | 1,651 | failure: input over 10 s (`31c072e303de0247`) |

Both inputs are one bug: an `xs:override` cycle (a document overrides one that includes it back) with a nameless
child of `xs:override` made the transformed documents grow exponentially up to the depth limit (minutes per
schema). Fixed in the commit that adds this entry; both inputs are kept as seeds in `xsd/testdata/fuzz` and
`TestOverrideCycleUnnamed` covers the case. The campaign has to be repeated on the final code.

Campaign `goxsdgo-f0b73bb` (commit `f0b73bb`, with the fix above) on pgx2 (linux/arm64, GB10),
2026-12-17 21:18 – 2026-12-18 02:06 CET, two fuzzers at once, 9 processes each (18 in total), test binaries built
with `-fuzz=Fuzz` (every log starts with "gathering baseline coverage"). Later commits up to `4126542` do not
change the code these fuzzers reach (the goxpath3go bump is in the separate module `xsd11`).

| Fuzzer | Package | Wall clock | Processes | Core-hours | Executions | New inputs | Result |
|---|---|---|---|---|---|---|---|
| `FuzzValidateV11` | `xsd` | 4 h 48 min | 9 | 24 | 1,453,751,676 | 2,188 | ok |
| `FuzzCompileV11` | `xsd` | 4 h 48 min | 9 | 24 | 1,023,349,105 | 2,786 | ok |

Total: 48 core-hours, 2.48 billion executions, no failure.

### Test corpora

| Date | Commit | Corpus | Result |
|---|---|---|---|
| 2026-12-20 | `4126542` | W3C test suite, XSD 1.1 mode (in scope) | goxsdgo 41,614 / 41,661; Xerces-J 2.12.2 (XSD 1.1 variant) 41,236 / 41,661, same verdict in 41,233 cases; every case Xerces-J passes and goxsdgo does not (20) is among the known failures ([differences.md](differences.md), KI-2); raw rows: [results/xerces11/](results/xerces11/summary.json) |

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
