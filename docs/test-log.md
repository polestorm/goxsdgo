# Test log

Releases, fuzzing campaigns and runs of the test corpora, one entry per event. Entries are appended, never
corrected. Earlier history (v0.1.0–v0.7.0, every campaign since 2026-11-25) is in [fuzzing.md](fuzzing.md) and
[testing.md](testing.md) (Polish). Fuzzing time is counted in core-hours per fuzzer: on pgx1 (NVIDIA GB10: 10 fast
and 10 slower cores) only the 10 fast cores count, so with P > 10 processes in a campaign a fuzzer gets
wall-clock time × its processes × 10/P; on P16 (i9-13980HX) likewise only the 8 fast cores (× 8/P).

## v0.10.0 — 2027-01-01

Module `github.com/polestorm/goxsdgo/xsd11` v0.10.0 (tag `xsd11/v0.10.0`) on goxpath3go v0.4.0 (was v0.3.0),
goregexgo v0.3.0 and goxmlgo v0.6.0; the core depends on goxmlgo v0.6.0 only and its code is the same as in
v0.9.0. Library code of `7377d6a`; the tags are on the commit that adds this entry, which changes documentation, the
counting of K5 in `tools/evidence` and the required core version in `xsd11/go.mod` and `tools/xerces11/go.mod`
only.

### Fuzzing

Release campaign on `7377d6a` (K5) for the two fuzzers of the module `xsd11`, job `goxsdgo-7377d6a` on M5 Pro
(darwin/arm64, Apple M5 Pro, Go 1.27.5), 2027-01-01 11:48 – 15:48 CET, 6 processes each (12 in total), test binaries
built with `-fuzz=Fuzz` (every log starts with "gathering baseline coverage").

| Fuzzer | Package | Station | Wall clock | Processes | Core-hours | Executions | New failing inputs | Result |
|---|---|---|---|---|---|---|---|---|
| `FuzzValidate11` | `xsd11` | M5 Pro | 4 h | 6 | 24 | 1,266,320,688 | 0 | ok |
| `FuzzCompile11` | `xsd11` | M5 Pro | 4 h | 6 | 24 | 1,187,066,290 | 0 | ok |

Total: 48 core-hours, 2.45 billion executions, no failure. The eight fuzzers of the core reach no code changed since
`e7457f5` (the difference is in the module `xsd11`, tools, documents and `.gitignore`), so their 24 core-hours each
from the campaign of v0.9.0 below count for this release; every fuzzer of v0.10.0 ran 24 core-hours on code
identical to the release, the longest wall-clock run was 12 h. Raw rows: [fuzzing.md](fuzzing.md), section "K5
campaign on candidate `7377d6a`", and the rule on nested modules in its section "Jak liczymy godziny do K5".

### Test corpora

Measured with Go 1.27.5 on Apple M4 (darwin/arm64).

| Date | Commit | Corpus | Result |
|---|---|---|---|
| 2027-01-01 | `7377d6a` | W3C XSD 1.0 test suite (in scope) | 39,369 / 39,439 passed, unchanged (core unchanged since v0.9.0) |
| 2027-01-01 | `7377d6a` | W3C test suite, XSD 1.1 mode (in scope) | 41,614 / 41,661 passed, unchanged (ratchet `testdata/w3c/xsdtests-1.1.ratchet`); the other 47: KI-19 |
| 2027-01-01 | `7377d6a` | MF schemas and documents | 170 / 170 schemas compile; 15 / 15 documents with the expected verdict and errors |

## v0.9.0 — 2026-12-31

XPath limits per document in XSD 1.1 mode (ADR 0017) and module `github.com/polestorm/goxsdgo/xsd11` v0.9.0 (tag
`xsd11/v0.9.0`, on goxpath3go v0.3.0, goregexgo v0.3.0 and goxmlgo v0.6.0; the core depends on goxmlgo v0.6.0
only). Library code of `e7457f5`; the tags are on the commit that adds this entry, which changes documentation and
the required core version in `xsd11/go.mod` and `tools/xerces11/go.mod` only.

### Fuzzing

Release campaign on `e7457f5` (K5), two jobs at once, 24 core-hours per fuzzer, test binaries built with
`-fuzz=Fuzz` (every log starts with "gathering baseline coverage"). Job `goxsdgo-e7457f5` on M5 Pro (darwin/arm64,
Apple M5 Pro, Go 1.26.6), 2026-12-30 16:40 – 2026-12-31 04:40 CET, six fuzzers, 2 processes each (12 in total); job
`goxsdgo-e7457f5-2` on P16 (linux/amd64, i9-13980HX, Go 1.27.5), 2026-12-30 13:47 – 2026-12-31 01:47 CET, four
fuzzers, 4 processes each (16 in total; only the 8 fast cores count, so 12 h × 4 × 8/16 = 24 core-hours). The two
stations ran different Go versions: M5 Pro had not yet been moved to Go 1.27.5.

| Fuzzer | Package | Station | Wall clock | Processes | Core-hours | Executions | New failing inputs | Result |
|---|---|---|---|---|---|---|---|---|
| `FuzzValidate` | `xsd` | M5 Pro | 12 h | 2 | 24 | 1,542,012,492 | 0 | ok |
| `FuzzCompile` | `xsd` | M5 Pro | 12 h | 2 | 24 | 1,567,058,701 | 0 | ok |
| `FuzzValidateV11` | `xsd` | M5 Pro | 12 h | 2 | 24 | 1,312,047,429 | 0 | ok |
| `FuzzCompileV11` | `xsd` | M5 Pro | 12 h | 2 | 24 | 1,335,676,632 | 0 | ok |
| `FuzzValidate11` | `xsd11` | M5 Pro | 12 h | 2 | 24 | 1,329,579,187 | 0 | ok |
| `FuzzCompile11` | `xsd11` | M5 Pro | 12 h | 2 | 24 | 1,244,501,766 | 0 | ok |
| `FuzzDecimal` | `internal/datatypes` | P16 | 12 h | 4 | 24 | 2,545,602,564 | 0 | ok |
| `FuzzLexical` | `internal/datatypes` | P16 | 12 h | 4 | 24 | 1,243,359,013 | 0 | ok |
| `FuzzRegexTranslate` | `internal/regex` | P16 | 12 h | 4 | 24 | 1,666,565,499 | 0 | ok |
| `FuzzContentModel` | `internal/schema` | P16 | 12 h | 4 | 24 | 1,850,320,215 | 0 | ok |

Total: 240 core-hours, 15.64 billion executions, no failure; every fuzzer of v0.9.0 ran 24 core-hours on the
release code, the longest wall-clock run was 12 h. Raw rows: [fuzzing.md](fuzzing.md), section "K5 campaign on
candidate `e7457f5`".

### Test corpora

Measured with Go 1.27.5 on Apple M4 (darwin/arm64) unless stated otherwise.

| Date | Commit | Corpus | Result |
|---|---|---|---|
| 2026-12-31 | `e7457f5` | W3C XSD 1.0 test suite (in scope) | 39,369 / 39,439 passed, unchanged; `TestDumpErrors` (56,522 lines) built with Go 1.26.12 identical to v0.8.0 (SHA-256 `c1abb66c…`); built with Go 1.27.5 `2f8a3d23…`, the same as v0.8.0 built with Go 1.27.5: 5 `Message` texts quote U+2FFC–U+2FFF literally instead of as `\u` escapes, because Go 1.27 treats them as printable ([testing.md](testing.md), row of 2026-12-30) |
| 2026-12-31 | `e7457f5` | W3C test suite, XSD 1.1 mode (in scope) | 41,614 / 41,661 passed, unchanged (ratchet `testdata/w3c/xsdtests-1.1.ratchet`); the other 47: KI-19 |
| 2026-12-31 | `e7457f5` | MF schemas and documents | 170 / 170 schemas compile; 15 / 15 documents with the expected verdict and errors |

## v0.8.0 — 2026-12-21

XSD 1.1 mode (ADR 0016) and module `github.com/polestorm/goxsdgo/xsd11` v0.8.0 (tag `xsd11/v0.8.0`, on
goxpath3go v0.2.0, goregexgo v0.3.0 and goxmlgo v0.6.0). Library code of `1ce471f`; the tags are on the commit that
adds this entry, which changes documentation and the required core version in `xsd11/go.mod` only.

### Fuzzing

Release campaign on `1ce471f` (K5), two jobs at once, 24 core-hours per fuzzer, test binaries built with
`-fuzz=Fuzz` (every log starts with "gathering baseline coverage"). Job `goxsdgo-1ce471f` on M5 Pro (darwin/arm64,
Apple M5 Pro), 2026-12-20 14:54 – 22:54 CET, four fuzzers, 3 processes each (12 in total); job `goxsdgo-1ce471f-2` on
pgx1 (linux/arm64, GB10), 2026-12-20 14:54 – 2026-12-21 00:30 CET, four fuzzers, 4 processes each (16 in total, so
9.6 h × 4 × 10/16 = 24 core-hours). The fuzzers of the module `xsd11` ran on a station for the first time.

| Fuzzer | Package | Station | Wall clock | Processes | Core-hours | Executions | New failing inputs | Result |
|---|---|---|---|---|---|---|---|---|
| `FuzzValidate` | `xsd` | M5 Pro | 8 h | 3 | 24 | 1,552,249,664 | 0 | ok |
| `FuzzCompile` | `xsd` | M5 Pro | 8 h | 3 | 24 | 1,091,043,119 | 0 | ok |
| `FuzzCompile11` | `xsd11` | M5 Pro | 8 h | 3 | 24 | 1,240,170,973 | 0 | ok |
| `FuzzValidate11` | `xsd11` | M5 Pro | 8 h | 3 | 24 | 1,408,757,807 | 0 | ok |
| `FuzzDecimal` | `internal/datatypes` | pgx1 | 9 h 36 min | 4 | 24 | 4,845,112,317 | 0 | ok |
| `FuzzLexical` | `internal/datatypes` | pgx1 | 9 h 36 min | 4 | 24 | 2,520,518,528 | 0 | ok |
| `FuzzRegexTranslate` | `internal/regex` | pgx1 | 9 h 36 min | 4 | 24 | 3,352,392,337 | 0 | ok |
| `FuzzContentModel` | `internal/schema` | pgx1 | 9 h 36 min | 4 | 24 | 2,953,880,105 | 0 | ok |

Total: 192 core-hours, 18.96 billion executions, no failure. Raw rows: [fuzzing.md](fuzzing.md), section
"Kampania K5 na kandydacie `1ce471f`". Together with the two campaigns of `FuzzCompileV11` and `FuzzValidateV11`
below (the second on code these fuzzers reach unchanged in `1ce471f`), every fuzzer of v0.8.0 ran 24 core-hours
without failure; the longest wall-clock run was 9 h 36 min.

Campaigns of the XSD 1.1 fuzzers of the core during stage 11.6:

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
| 2026-12-21 | `1ce471f` | W3C XSD 1.0 test suite (in scope) | 39,369 / 39,439 passed, unchanged; every reported error identical to v0.7.1 (`TestDumpErrors`, SHA-256 `c1abb66c…`, 56,522 lines) |
| 2026-12-21 | `1ce471f` | W3C test suite, XSD 1.1 mode (in scope) | 41,614 / 41,661 passed (ratchet `testdata/w3c/xsdtests-1.1.ratchet`); the other 47: KI-19 |
| 2026-12-21 | `1ce471f` | MF schemas and documents | 170 / 170 schemas compile; 15 / 15 documents with the expected verdict and errors |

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
