# Known issues and limitations

Known anomalies and deliberate limits of goxsdgo, with an assessment of the risk for a consumer and a workaround.
Every release updates this page ([CHANGELOG.md](../CHANGELOG.md)); a closed issue keeps its entry with the version
that closed it. Differences case by case: [differences.md](differences.md) (Polish) and
[differences-libxml2.md](differences-libxml2.md). From v0.5.0 the XML reader is the module
[goxmlgo](https://github.com/polestorm/goxmlgo); the reader's own limits and differences are listed there
(`docs/differences.md`); those a validator user meets are also here.

Risk: **low** — no effect on the MF corpus or on typical configuration schemas; **medium** — a consumer can meet
it and has to know; **high** — can change a verdict without a visible sign. No high entry is open.

## Open

| # | Issue | Risk | Workaround |
|---|---|---|---|
| KI-1 | **Different verdicts from libxml2** in 530 W3C cases (schemas mostly; in 521 of them the test suite agrees with goxsdgo). A schema or a document accepted by libxml2 can be rejected, or the other way round. On the MF corpus (170 schemas, 15 documents) both give the same verdicts. | medium | Before switching from libxml2, run both on your own schemas and documents; categories and their effect: [differences.md](differences.md). |
| KI-2 | **70 W3C cases** in scope fail where goxsdgo follows the text of the recommendation and the suite reads it differently (names by XML 1.0 2e, missing components, a few disputed or queried cases). | low | `NameRules: NamesXML10Edition5` for names by XML 1.0 5e; the rest is explained per case in [differences.md](differences.md). |
| KI-3 | **Content models that need more than 1024 configurations** (counters inside ambiguous nested repetitions) stop with `ErrLimit` instead of a verdict (4 W3C cases). | low | `ErrLimit` is never a verdict: treat it as "not validated". Such models are not in the MF schemas. |
| KI-18 | **Slow matching with very large quantifiers**: when a `pattern` has a quantifier in the thousands and the value is about as long, matching time grows with the product of the two. `[0-9]{1,5000}` on 5,000 digits takes 0.1 s, `[0-9]{1,20000}` on 20,000 digits 1.6 s, `[0-9]{1,100000}` on 60,000 digits 42 s (Apple M4, code of `6eccbbd`, 2026-12-14). The verdict is correct. Only a schema with such a pattern is affected; the largest quantifier in the MF schemas is 127. | medium | Use `[0-9]+` with the facet `maxLength` instead of `[0-9]{1,100000}`: the same values, linear time (60,000 digits in 2 ms). For schemas from an untrusted source run the validation with a time limit of your own. |
| KI-5 | **Compilation time grows a little faster than linearly with very large schemas** (a sequence of thousands of elements, many wildcards: about n^1.3–1.5 at 4n). Validation time stays linear in the size of the document. | low | Not visible on real schemas (MF schemas compile in milliseconds); compile once and reuse the `Set`. |
| KI-6 | **External entities and the external DTD subset are never read** (by the reader, goxmlgo); a document that needs them is rejected (`unsupported-*`). Conditional sections in parameter entities are not supported. | low | By design (safety). Expand such documents before validation. |
| KI-7 | **Encodings**: UTF-8, UTF-16, ISO-8859-1 and US-ASCII only; other encodings give `xml-encoding-unsupported`. | low | Convert to UTF-8 before validation. |
| KI-8 | **`xml:id` is an ID only when the DTD declares it** (`xmlreader.Attr.Type` of goxmlgo); the xml:id recommendation is not applied. For XSD validation `xml:id` follows the schema, as the recommendation requires. | low | Declare it, or treat `xml:id` as an ID in the consumer. |
| KI-9 | **Schemas downloaded through `xsd/resolve` with `Network` on depend on the server**: the same program can compile a different schema when the server changes a file. | medium | Keep the cache (or a `Dir`) under version control; check `Set.Documents()` hashes; turn `Network` off in production. |
| KI-10 | **Not in scope**: XSD 1.1, DTD validation, XSLT, XPath beyond identity constraints, generating Go types. | — | Another tool. |
| KI-11 | **The API may change before 1.0** (open question 5: a read-only schema model is planned). | low | Pin the version; every change has an impact class in the changelog. |
| KI-12 | **`time` with a timezone across midnight**: the canonical form of `20:00:00-07:00` is `03:00:00Z` (Part 2, 3.2.8.2: UTC, the day dropped), but by the order of 3.2.8 (a reference date) the two values differ by one day. The recommendation itself is inconsistent here; goxsdgo applies both rules as written. So `OnValue` reports `03:00:00Z`, and an enumeration `03:00:00Z` does not accept `20:00:00-07:00`. | low | Write `time` values and enumerations in UTC. Found by fuzzing (docs/fuzzing.md). |

## Closed

| # | Issue | Affected | Fixed in |
|---|---|---|---|
| KI-17 | **The quantifier `{0,}` matched only the empty string**: with a `pattern` such as `[0-9]{0,}` a valid value (`1`) was rejected with `cvc-pattern-valid`. `*`, `{1,}` and `{0,m}` worked. The MF schemas do not use `{0,}`; the W3C suite does not detect the defect. Found by comparing with a second, independent engine. | v0.1.0 – v0.7.0 | v0.7.1 |
| KI-4 | **24 h of fuzzing (K5) not complete for the current code**: every campaign up to v0.6.0 ran test binaries without coverage instrumentation, so none counted; instrumented campaigns from 2026-12-03 found KI-14, KI-15 and KI-16. | v0.1.0 – v0.6.0 | v0.7.0: six fuzzers, 24 core-hours each (12 h × 2 processes, M5 Pro) on `0ea74f9` without failure |
| KI-13 | **Input in small reads**: the XML declaration read in pieces (`iotest.OneByteReader`, a small first network packet) panicked in the reader ("slice bounds out of range"), so also in `xsd.Set.Validate`, or gave a false `xml-decl`; `<?xml version="1.0" ?><a/>` was rejected with `xml-eof` even in one read; the error code for a disallowed ASCII character right after a name depended on where a read ended. Workaround for affected versions: read the first bytes in one piece, `head := make([]byte, 512); n, _ := io.ReadFull(r, head); r = io.MultiReader(bytes.NewReader(head[:n]), r)` (`bufio.Reader` does not help: it passes large reads straight to the source); a document of only a declaration with white space before `?>` and a short root element stays rejected. | v0.1.0 – v0.4.0 | v0.4.1; [CHANGELOG.md](../CHANGELOG.md) |
| KI-14 | **Canonical form of a huge `duration` beyond the limit**: a `duration` of more than 999999999999999 days (e.g. `PT100000000000000000000S`) or of more years than that got a canonical form with a field of 16 digits, which goxsdgo then rejected (`OnValue`, enumerations compared by the canonical string). Validity of literals was not affected. Found by fuzzing (docs/fuzzing.md). | v0.1.0 – v0.6.0 | v0.7.0 |
| KI-15 | **Small pattern, huge memory**: a `pattern` with a large quantifier inside a repeated group, such as `((0|000|000|000{1111117}){73})` (30 characters), took 10 GB of memory and several seconds to compile, also in `xsd.Compile`; a schema from an untrusted source could exhaust memory. The 1 MiB limit on the translated expression did not catch it. | v0.1.0 – v0.6.0 | v0.7.0: `regex-too-large` above about one million RE2 instructions |
| KI-16 | **Year 0000 after a time zone**: a `dateTime` with a time zone (`0001-01-01T00:00:00+10:00`), with `24:00:00` (`-0001-12-31T24:00:00`) or a `date` with a time zone moved across 1 January 0001 got the value and canonical form in year `0000`, which XSD 1.0 does not have and goxsdgo rejected as a literal; such values compared unequal to the same instant written in UTC. Found by fuzzing (docs/fuzzing.md). | v0.1.0 – v0.6.0 | v0.7.0 |
