# Move to goxmlgo v0.6.0: before and after

Measured 2026-12-16 22:37–22:50 on an Apple M4 (macOS, on AC power; load average 1.6–2.9 on 10 cores, `load.txt`).
**Before**: goxsdgo `3fb9e27` (clean tree) with goxmlgo v0.5.0. **After**: the same code with goxmlgo v0.6.0 in
the main module, `tools/compare` and `tools/bench`, and the delegated requirements pointing to v0.6.0 (measured as
the uncommitted tree on top of `3fb9e27`; `environment-after.json` says `dirty`). goxmlgo v0.6.0 adds
`Reader.UnparsedEntityURI` and keeps the token stream and the errors of v0.5.0; goxsdgo needs the new version because
goxpath3go, which the XSD 1.1 module will use (ADR 0016, stage 11.4), requires it.
Method: as for the move to goxmlgo v0.5.0 ([../../methodology.md](../../methodology.md#switching-to-goxmlgo-validation-before-and-after)).
Library tests ran with Go 1.26.6; `tools/bench` with Go 1.27.0 (its `go.mod` asks for it).

## Results

| Check | Before (goxmlgo v0.5.0) | After (v0.6.0) |
|---|---|---|
| Errors of every in-scope W3C case and corpus document (`TestDumpErrors`, 56,522 lines), SHA-256 | `c1abb66c…` | identical byte for byte |
| W3C XSD suite (`TestW3CSuite`) | 39,369 / 39,439 | same |
| W3C XSD suite in XSD 1.1 mode (`TestW3CSuite11`) | 40,905 / 41,661 | same, ratchet unchanged |
| MF schemas / documents | 170 / 170, 15 / 15 | same |
| Ratchets `testdata/**/*.ratchet` | — | unchanged |
| Comparison with libxml2 2.15.4 (`tools/compare w3c`, `corpus`): every `out/compare/*.tsv` | — | identical |
| 20 / 60 / 200 MB JPK, goxsdgo median of 5 | 0.36 / 1.07 / 3.57 s | 0.36 / 1.08 / 3.57 s |
| Same, xmllint (system libxml2 2.9.13) in the same run | 0.29 / 0.86 / 2.86 s | 0.29 / 0.85 / 2.82 s |
| Maximum resident set, goxsdgo, 200 MB | 26.1 MB | 25.9 MB |
| `BenchmarkValidateJPK`, 15 pairs run back to back, median | 367.2 ms | 369.2 ms |
| Same, median of after / before per pair | — | 1.007 (range 0.995–1.011) |

With the bump alone, the only failing test was `TestRequirementsCovered`: the delegated requirements XML-001 to
XML-018 and DT-019 still named goxmlgo v0.5.0. goxmlgo v0.6.0 still has all of them (and CH-001, CH-004), so the
"after" state only changes the version they name.

**Speed: no measurable difference.** The whole-program times are equal to 10 ms; `BenchmarkValidateJPK` is 0.7%
slower in the median pair, within the spread between two runs of the same binary seen in earlier measurements
(about 1%).

Files: `perf-before.json`, `perf-after.json` and `perf-log.txt` (output of `bench perf`), `environment-*.json`,
`validate-bench.txt` (the 15 pairs), `load.txt`.
