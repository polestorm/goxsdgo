# Changelog

Every release lists its changes with an impact class and the requirements they touch (IDs from
[`requirements/`](requirements/)). Impact classes:

| Class | Meaning | What a consumer should do |
|---|---|---|
| 0 | no change of behaviour (refactoring, documentation, tests) | nothing; regression run |
| 1 | change of behaviour within a requirement (a bug fix) | regression run; read the linked known issue |
| 2 | new or changed requirement (a new function, another criterion) | review the requirement and its tests |
| 3 | incompatible change (API, data format) | as 2, and follow the migration note |

Tags up to v0.3.0 are annotated, not signed; from v0.4.0 on, tags are signed. Known limitations:
[docs/known-issues.md](docs/known-issues.md).

## v0.10.0 (2027-01-01)

Module `github.com/polestorm/goxsdgo/xsd11` v0.10.0 (tag `xsd11/v0.10.0`) on goxpath3go v0.4.0. The core is the
same as in v0.9.0; XSD 1.0 mode reports every error exactly as v0.9.0.

- **Class 0.** Release campaign (K5) on `7377d6a`: the two fuzzers of the module `xsd11`, 24 core-hours each,
  without failure; the eight fuzzers of the core keep their 24 core-hours from v0.9.0, because the core is
  unchanged. `tools/evidence` now counts a change in the nested module `xsd11` only against its own fuzzers, and
  does not count `.gitignore` as library code ([docs/fuzzing.md](docs/fuzzing.md)). VER-001, EVD-003.

- **Class 2.** XSD 1.1 mode: module `xsd11` on goxpath3go v0.4.0 (was v0.3.0; goxmlgo v0.6.0 and goregexgo v0.3.0
  unchanged). goxpath3go now refuses to compile an expression with more than 100,000 links of chains (binary
  operators, path steps, predicates, calls), so a schema with such an assertion, assertion facet or type
  alternative is rejected with `as-props-correct.2` or `ta-props-correct.2`; before, it compiled. Ordinary
  expressions are far below the limit. Limits given to an evaluation next to a budget now apply to that evaluation
  instead of being a usage error; `xsd11` does not combine them, so its behaviour is unchanged. The core and XSD 1.0
  mode are unchanged. VER-042.
- **Class 0.** The commit of v0.9.0 added by mistake the binary `tools/xerces11/xerces11` (8.9 MB, a build of the
  comparison tool, not part of any module zip: `tools/xerces11` is a module of its own and not published); it is
  removed and ignored. VER-001.

## v0.9.0 (2026-12-31)

XPath limits per document in XSD 1.1 mode (ADR 0017) and module `github.com/polestorm/goxsdgo/xsd11` v0.9.0 (tag
`xsd11/v0.9.0`) on goxpath3go v0.3.0. XSD 1.0 mode, the default, reports every error of every in-scope W3C case and
corpus document exactly as v0.8.0 (`TestDumpErrors`, when built with the same Go version).

- **Class 0.** Release campaign (K5) on `e7457f5`: all ten fuzzers (six of the core, two of XSD 1.1 mode in the
  core, two of the module `xsd11`), 24 core-hours each, without failure ([docs/test-log.md](docs/test-log.md)).
  VER-001.

- **Class 2.** XSD 1.1 mode: two new limits for XPath evaluation on untrusted documents (ADR 0017).
  `DocumentLimits.MaxXPathMemory` limits the memory estimate of the values one evaluation creates (default 64 MiB),
  and `DocumentLimits.MaxXPathDocumentSteps` limits the steps of all evaluations of one document together, that is
  assertions, assertion facets and type alternatives (default 1,000,000,000). Before, only each evaluation was
  limited, so a document with many asserted elements could take the step limit of one evaluation many times over.
  Exceeding a limit ends validation with `ErrLimit`. The interface `xsd/xpath` gets `Limits.MaxMemory` and
  `Limits.Budget` (additions only). Module `xsd11` on goxpath3go v0.3.0 (was v0.2.0; goxmlgo v0.6.0 and goregexgo
  v0.3.0 unchanged), which provides the memory estimate and budgets. XSD 1.0 mode is unchanged. VER-041.

## v0.8.0 (2026-12-21)

XSD 1.1 mode (`Config.Version = Version11`, ADR 0016) and the new module `github.com/polestorm/goxsdgo/xsd11`
v0.8.0 (tag `xsd11/v0.8.0`), which gives XSD 1.1 its XPath engine (assertions, the `assertion` facet, type
alternatives) on goxpath3go v0.2.0. Programs that do not import `xsd11` do not depend on goxpath3go. XSD 1.0 mode,
the default, reports every error of every in-scope W3C case and corpus document exactly as v0.7.1
(`TestDumpErrors`). Limits of XSD 1.1 mode: KI-19 in [docs/known-issues.md](docs/known-issues.md).

- **Class 0.** Release campaign (K5) on `1ce471f`: the six fuzzers of the core and the two fuzzers of the module
  `xsd11`, 24 core-hours each, without failure; with the two XSD 1.1 fuzzers of the core (24 core-hours each on
  `f0b73bb`) every fuzzer of v0.8.0 ran 24 core-hours ([docs/test-log.md](docs/test-log.md)). The evidence package
  (`tools/evidence`) also runs the tests of the module `xsd11`, so requirements tested there are traced. VER-001.

- **Class 0.** XSD 1.1 mode compared with Xerces-J 2.12.2 (XSD 1.1 variant) on the W3C suite: goxsdgo passes
  41,614 of 41,661 in-scope cases, Xerces-J 41,236; the 20 cases where only Xerces-J passes are known
  differences. New tool `tools/xerces11` (a separate module; Xerces-J runs as a black box through JAXP in
  Nashorn), method in [docs/methodology.md](docs/methodology.md), raw results in `docs/results/xerces11/`.
  VER-001.

- **Class 0.** Documentation: KI-10 no longer lists XSD 1.1 as out of scope; the new KI-19 describes the limits
  of XSD 1.1 mode (not yet in a release, 47 W3C cases that do not pass, the state limit of semantic
  restriction, the XPath engine in the module `xsd11`). The 24 core-hour fuzz campaign of both 1.1 fuzzers on
  `f0b73bb` found no failure ([docs/test-log.md](docs/test-log.md)). VER-001.

- **Class 1.** Module `xsd11` on goxpath3go v0.2.0 (was v0.1.0; indirectly goregexgo v0.3.0, was v0.1.0). The
  default collection of assertions and type alternatives is empty (part 1, 3.13.4.1): `fn:collection()` without
  a URI gives the empty sequence instead of the dynamic error FODC0002. The core module is unchanged (it does
  not depend on goxpath3go). The W3C suite in 1.1 mode: 41,614 of 41,661 (+1, cta0022). VER-023.

- **Class 1.** XSD 1.1 mode: compiling a schema in which `xs:override` closes a cycle with `xs:include` (a
  document overrides a document that includes it back) and an override has a child without a name took
  minutes, because every pass of the cycle added a copy of that child to the transformed documents. A child
  identical to a child of the overriding element now counts as replaced, so the schema is rejected at once
  (`sfs-attribute-required`). Found by `FuzzCompileV11` and `FuzzValidateV11` on pgx2
  ([docs/test-log.md](docs/test-log.md)). XSD 1.0 mode is unchanged. VER-029.

- **Class 2.** XSD 1.1 mode, stage 11.6, step 6 (ADR 0016). A model group redefined in `xs:redefine` without a
  reference to itself must accept a subset of the element sequences of the original group (part 1, 4.2.4,
  clause 6.2.2), checked on languages as for semantic restriction, without comparing bindings. Before, 1.1 mode
  applied the XSD 1.0 particle rules, so an `all` group redefined with the same elements in another order was
  rejected. XSD 1.0 mode is unchanged. particlesZ033_g is listed in `docs/differences.md`: the suite expects
  the 1.0 Unique Particle Attribution error, which 1.1 does not have. The W3C suite in 1.1 mode: 41,613 of
  41,661 (+1). VER-040.

- **Class 2.** XSD 1.1 mode, stage 11.6, step 5 (ADR 0016). (1) `mixed` on `complexType` and on `complexContent`
  must agree (`src-ct.5`). (2) `notQName="##defined"` on an attribute wildcard no longer excludes the built-in
  `xml:` attributes. (3) Identity constraints ignore skipped nodes (part 1, 3.11.4). (4) Element Declarations
  Consistent also compares the type table of a global declaration that a strict or lax wildcard of the model
  matches. Also fixed: the final schema checks did not see global element declarations, so in 1.1 mode the
  semantic restriction check (stage 11.5) treated strict and lax wildcards of the base as if no global
  declaration existed; a restriction that is not valid because of that binding is now rejected. XSD 1.0 mode is
  unchanged. The W3C suite in 1.1 mode: 41,612 of 41,661 (+12). VER-030, VER-036, VER-037, VER-038, VER-039.

- **Class 2.** XSD 1.1 mode, stage 11.6, step 4 (ADR 0016). (1) A union restricted by facets keeps its facets
  when it is a member of another union. (2) In identity constraints, a list with one item equals that item
  (part 2, 2.2.3). (3) Substitution groups include abstract declarations (part 1, 3.3.6.2), so they take part in
  Unique Particle Attribution and Element Declarations Consistent. An element with an abstract declaration is now
  rejected with `cvc-elt.2` instead of `cvc-complex-type.2.4`, and abstract declarations are left out of the
  expected names in messages. (4) In both modes, an attribute use for `xsi:type` or
  `xsi:noNamespaceSchemaLocation` with `use="required"` is satisfied when the attribute is present; before, the
  element was rejected with `cvc-complex-type.4`. In XSD 1.0 such a use needs a schema that imports the XSI
  namespace; the error dump of the corpora is unchanged. The W3C suite in 1.1 mode: 41,600 of 41,661 (+9).
  VER-032, VER-034, VER-035, VAL-008.

- **Class 2.** XSD 1.1 mode, stage 11.6, step 3 (ADR 0016): two simple type rules of XSD 1.1. A member of a union
  counts as derived from the union only if neither the union nor any union between them has facets (part 1,
  3.16.6.3, clause 2.2.4). So `xsi:type` can no longer select a member of a union restricted by a pattern or an
  enumeration. A list of `xs:NOTATION` or a union with an `xs:NOTATION` member, without an enumeration, is now
  rejected in a declaration with `enumeration-required-notation` (part 2, 3.3.19). XSD 1.0 mode is unchanged.
  The W3C suite in 1.1 mode: 41,591 of 41,661 (+11). VER-032, VER-033.

- **Class 2.** XSD 1.1 mode, stage 11.6, step 2 (ADR 0016): the locally declared type (part 1, 3.4.4.1). In 1.1 mode
  the type of a child element or attribute must be the type that the parent's type, or one of its base types,
  declares for that name, or be derived from it. This matters for children and attributes matched by a wildcard
  whose global declaration has another type. The new code is `cvc-complex-type.5`. XSD 1.0 mode is unchanged. The
  W3C suite in 1.1 mode: 41,580 of 41,661 (+11). VER-031.

- **Class 0.** XSD 1.1 mode, stage 11.6, step 1 (ADR 0016): the fuzzers `FuzzCompileV11` and `FuzzValidateV11` run
  1.1 mode in package `xsd` without an XPath engine, on two schema documents. Tests only.

- **Class 2.** XSD 1.1 mode, stage 11.5, step 3 (ADR 0016): a complex type restriction with element content is
  checked by its meaning (part 1, 3.4.6.4). Every sequence of children valid for the restriction must be valid for
  the base, and the base's binding of each child must subsume the restriction's. The particle mapping rules of
  XSD 1.0 now decide only when the check exceeds its state limit. The error message shows an example sequence.
  Some restrictions that XSD 1.0 rejects are now accepted in 1.1 mode, for example an optional `xs:all` restricted
  to a sequence; see `docs/differences.md`. In a `complexContent` restriction, `xs:openContent` now requires a
  particle, as in the 1.1 schema for schemas. XSD 1.0 mode is unchanged. The W3C suite in 1.1 mode: 41,569 of
  41,661 (+31, −3). VER-030.

- **Class 2.** XSD 1.1 mode, stage 11.5, step 2 (ADR 0016): `xs:override` (part 1, 4.2.5 and appendix F.2). The
  overridden document contributes its components with those named by the override's children replaced, also in
  the documents it includes or overrides; children that match nothing are ignored. New codes `src-override.1`
  (not a schema document) and `src-override.2` (different target namespace). No XSD 1.1 construct gives
  `unsupported-xsd11` any more. XSD 1.0 mode is unchanged: there, `xs:override` is an unknown schema element. The
  W3C suite in 1.1 mode: 41,541 of 41,661 (+95). VER-002, VER-029.

- **Class 2.** XSD 1.1 mode, stage 11.5, step 1 (ADR 0016): conditional inclusion (part 1, 4.2.2). Before a schema
  document is used, elements whose `vc:minVersion`, `vc:maxVersion`, `vc:typeAvailable`, `vc:typeUnavailable`,
  `vc:facetAvailable` or `vc:facetUnavailable` do not match an XSD 1.1 processor are removed with their
  descendants. A value that is not a decimal or not a list of QNames is a schema error (`src-cip.1`, `src-cip.2`).
  Until now, `vc:` attributes made compilation fail with `unsupported-xsd11`. XSD 1.0 mode is unchanged: there,
  `vc:` attributes are foreign attributes. The W3C suite in 1.1 mode: 41,446 of 41,661 (+70). VER-002, VER-028.

- **Class 1.** XSD 1.1 mode, stage 11.4, step 5 (ADR 0016): `fn:base-uri` in assertions and type alternatives
  returns the document name given to `Set.ValidateDocument`, adjusted by `xml:base`. The XPath interface changes
  accordingly: `xpath.Engine.NewTree` takes `xpath.TreeOptions` (limits and the base URI); the package has not been
  released yet. XSD 1.0 mode is unchanged. The W3C suite in 1.1 mode: 41,376 of 41,661 (+1). VER-026.

- **Class 0.** XSD 1.1 mode, stage 11.4, step 4 (ADR 0016): fuzzers `FuzzCompile11` and `FuzzValidate11` in the
  module `xsd11` (seeds with assertions, the assertion facet, type alternatives and `xs:error`) and the benchmark
  `BenchmarkCost11`, which repeats the cost measurement of ADR 0016: on 100,000 elements, a type alternative adds
  about a quarter to the validation time and an assertion multiplies it by about 2.3. Tests only. VER-023,
  VER-025, VER-026.

- **Class 2.** XSD 1.1 mode, stage 11.4, step 3 (ADR 0016): type alternatives (`xs:alternative`, conditional type
  assignment) and the built-in type `xs:error`. An element's type is chosen by its declaration's type table before
  `xsi:type` is considered; the tests see the element with its own and its inherited attributes, and a dynamic
  error counts as false. An element or attribute whose type is `xs:error` is invalid (new code `xs-error-type`).
  Schema checks: `src-ta`, `src-element.5`, `ta-props-correct.2`, `e-props-correct.7`, and equivalent type tables
  in Element Declarations Consistent and in particle restriction. Tests using `fn:base-uri` do not see a document
  URI yet. XSD 1.0 mode is unchanged. The W3C suite in 1.1 mode: 41,375 of 41,661 (+171). VER-002, VER-026,
  VER-027.

- **Class 2.** XSD 1.1 mode, stage 11.4, step 2 (ADR 0016): the assertion facet (`xs:assertion`) on simple types
  of every variety and on simple content restrictions. `$value` is the typed value of the checked value under the
  type, with no context item; the facet applies wherever the type does, including list items and the choice of a
  union's member. New code `cvc-assertions-valid`; an evaluation over `MaxXPathSteps` is `ErrLimit`. XSD 1.0 mode
  is unchanged. The W3C suite in 1.1 mode: 41,204 of 41,661 (+89). VER-002, VER-025.

- **Class 2.** XSD 1.1 mode, stage 11.4, step 1 (ADR 0016): assertions on complex types (`xs:assert`). The core
  module still has no XPath engine: the new package `xsd/xpath` is the interface, and the new module
  `github.com/polestorm/goxsdgo/xsd11` implements it on goxpath3go v0.1.0; a caller passes
  `xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath()}`. Without an engine, a schema with `xs:assert`,
  `xs:assertion` or `xs:alternative` fails with the new code `xsd11-xpath-engine`. An assertion is evaluated at
  the end of its element on a copy of the element's subtree with the types from validation; new codes
  `as-props-correct.2` (the test is not valid XPath 2.0) and `cvc-assertion` (not satisfied). New
  `DocumentLimits` fields `MaxAssertionNodes`, `MaxAssertionText` and `MaxXPathSteps` bound the copies and the
  evaluation (`ErrLimit`). `xpathDefaultNamespace` on `xs:schema`, `xs:assert`, `xs:selector` and `xs:field`.
  The 1.1 ratchet is now written by the test of the `xsd11` module; the core test skips the cases that need an
  engine and only checks it. XSD 1.0 mode is unchanged. The W3C suite in 1.1 mode: 41,115 of 41,661 (+210).
  VER-001, VER-002, VER-023, VER-024.

- **Class 0.** The W3C suite runner moves from the tests of `xsd` to `internal/w3crun`, so that the coming module
  `xsd11` (ADR 0016, stage 11.4) can run the same suite with an XPath engine. A run that cannot decide some cases
  (the core without an engine) only checks the ratchet and does not rewrite it. Results unchanged. VER-001, VAL-021.

- **Class 0.** The XML reader is goxmlgo v0.6.0 (was v0.5.0), which goxpath3go needs for the coming XSD 1.1 module
  (ADR 0016). The new version only adds `Reader.UnparsedEntityURI`; validation results are unchanged: every error of
  every in-scope W3C case and corpus document is byte for byte the same (`TestDumpErrors`), K1–K3, both W3C ratchets
  and the comparison with libxml2 unchanged, speed within noise
  ([docs/results/goxmlgo-v0.6.0/](docs/results/goxmlgo-v0.6.0/README.md)). Delegated requirements XML-001 to
  XML-018 and DT-019 point to goxmlgo v0.6.0.

- **Class 2.** XSD 1.1 mode, stage 11.3, step 7 (ADR 0016), which completes stage 11.3: `ref` on `xs:key`,
  `xs:unique` and `xs:keyref` (the element gets the referenced identity constraint), with the new codes
  `src-identity-constraint.1`–`.5`, and a list of heads in `substitutionGroup` (the element joins the substitution
  group of every head, takes the type of the first head and must be derived from the type of each). XSD 1.0 mode is
  unchanged. The W3C suite in 1.1 mode: 40,905 of 41,661 (+34). VER-021, VER-022.

- **Class 2.** XSD 1.1 mode, stage 11.3, step 6 (ADR 0016): the `inheritable` attribute on attribute
  declarations and uses. A restriction (or a redefined attribute group) must keep the `inheritable` value of the
  base use (new own code `attribute-inheritable`). Inherited attributes are used by type alternatives and
  assertions in stage 11.4; no W3C case changes yet (40,871 of 41,661). XSD 1.0 mode is unchanged. VER-002,
  VER-020.

- **Class 2.** XSD 1.1 mode, stage 11.3, step 5 (ADR 0016): `targetNamespace` on local element and attribute
  declarations. A namespace other than the schema document's target namespace is allowed only inside a restriction
  of a complex type other than `xs:anyType`. New codes `src-element.4` and `src-attribute.6`. XSD 1.0 mode is
  unchanged. The W3C suite in 1.1 mode: 40,871 of 41,661 (+33). VER-002, VER-019.

- **Class 2.** XSD 1.1 mode, stage 11.3, step 4 (ADR 0016): `defaultAttributes` on `xs:schema` and
  `defaultAttributesApply` on `xs:complexType`. The named attribute group is added to every complex type of the
  schema document, as if referenced last, unless the type sets `defaultAttributesApply="false"`. XSD 1.0 mode is
  unchanged. The W3C suite in 1.1 mode: 40,838 of 41,661 (+45). VER-002, VER-018.

- **Class 2.** XSD 1.1 mode, stage 11.3, step 3 (ADR 0016): open content. `xs:openContent` (modes `interleave`,
  `suffix`, `none`) and `xs:defaultOpenContent` (with `appliesToEmpty`): an element the content model cannot take at
  that point is attributed to the open content wildcard, anywhere (`interleave`) or only after the model
  (`suffix`). Extensions inherit the open content of the base (the union of both wildcards); restrictions may not
  widen it. New codes `cos-ct-extends.1.4.3.2.2.3`, `cos-ct-extends.1.4.3.2.2.4` and `src-ct-open-content`. XSD 1.0
  mode is unchanged. The W3C suite in 1.1 mode: 40,793 of 41,661 (+176). VER-002, VER-017.

- **Class 2.** XSD 1.1 mode, stage 11.3, step 2 (ADR 0016): `xs:all` of XSD 1.1. Element particles with any
  `minOccurs` and `maxOccurs`, wildcards and references to `all` groups inside `xs:all` (new codes
  `cos-all-limited.1.3` and `cos-all-limited.2`); an element whose element particle is used up or missing can match a
  wildcard. A type with `xs:all` extended by `xs:all` gets one `all` group with the same `minOccurs` (new code
  `cos-ct-extends.1.4.3.2.2.2`); mixed content without a particle keeps the `all` group of the base. Matching stays
  linear (`TestPathological`). XSD 1.0 mode is unchanged. The W3C suite in 1.1 mode: 40,617 of 41,661 (+114, −1:
  wild069 passed only because `xs:any` in `xs:all` was a schema error; it needs the restriction rules of stage 11.5).
  VER-016.

- **Class 2.** XSD 1.1 mode, stage 11.3, step 1 (ADR 0016): wildcards of XSD 1.1 (Part 1, 3.10). `notNamespace`
  (a "not" constraint with a set of namespaces), `notQName` with QNames, `##defined` and `##definedSibling`, the new
  codes `src-wildcard` (`namespace` together with `notNamespace`) and `w-props-correct` (a name in `notQName` outside
  the namespaces the wildcard allows); `##other` excludes the target namespace and no namespace. Union, intersection
  and subset of wildcards follow XSD 1.1 (always expressible, with excluded names). These attributes are no longer
  `unsupported-xsd11`. XSD 1.0 mode is unchanged (same W3C result, same error dump). The W3C suite in 1.1 mode:
  40,504 of 41,661 (+246). VER-002, VER-015.

- **Class 1.** XSD 1.1 mode: an ID in the content of the root element no longer enters the ID/IDREF table, because in
  XSD 1.1 it binds to the parent element and the root has none (Part 1, 3.17.5.2); an IDREF to it is now
  `cvc-id.1`. Test harness: file names in the W3C suite are case-sensitive on every system, so macOS gives the same
  result as Linux CI (eight IBM ID cases point to their schema with a different letter case). The W3C suite in 1.1
  mode: 40,258 of 41,661. XSD 1.0 mode unchanged. VER-004.

- **Class 2.** XSD 1.1 mode, stage 11.2 (ADR 0016): datatypes of XSD 1.1 Part 2. New built-in types
  `xs:anyAtomicType`, `xs:dateTimeStamp`, `xs:dayTimeDuration` and `xs:yearMonthDuration`, visible only in
  `Version11` mode (in schemas and in `xsi:type`); the `explicitTimezone` facet with the new codes
  `cvc-explicitTimezone-valid` and `timezone-valid-restriction`; `+INF` for `float` and `double`; any string for
  `anyURI`; year `0000` with astronomical years (`0000` is 1 BCE, `-0001` is 2 BCE); `time` values with a time zone
  compared on the time line without wrapping the day, also in identity constraints; `final="extension"` on simple
  types. `xs:anyAtomicType` cannot be a restriction base, union member or list item. `xs:precisionDecimal` is not
  part of the recommendation and is an unknown type (`src-resolve`), no longer `unsupported-xsd11`. XSD 1.0 mode
  is unchanged (same W3C result, same error dump). The W3C suite in 1.1 mode: 40,252 of 41,661 cases (+278).
  VER-013, VER-014.

- **Class 2.** XSD 1.1 mode, first stage (ADR 0016, stage 11.1). `Config.Version` selects the recommendation: the zero
  value `Version10` keeps XSD 1.0 Second Edition and every result of earlier releases; `Version11` applies the rules
  XSD 1.1 changed: patterns with a hyphen after a range and unknown block names (Part 2, G.4.2), ID attributes and
  elements with default or fixed values, several ID attributes on one element, IDs bound to their owner and IDs
  through unions, cycles between attribute groups, an element particle competing with a wildcard (the element wins),
  `src-attribute.5` (fixed with `use="prohibited"`), `xs:anySimpleType` not allowed as a union member, list item or
  simple content base, complex content extending simple content, the XSI namespace without `xs:import`, and late
  `xsi:schemaLocation` hints; name types follow XML 1.0 Fifth Edition. XSD 1.1 constructs not implemented yet
  (assertions, type alternatives, `xs:override`, open content, `vc:`, new built-in types, `notQName`…) fail
  `Compile` with the new code `unsupported-xsd11` wrapping `errors.ErrUnsupported`, never with a verdict. The W3C
  suite in 1.1 mode has its own ratchet: 39,974 of 41,661 cases in scope pass. The mode is experimental and not part
  of criteria K1–K9. New codes: `src-attribute.5`, `unsupported-xsd11`. VER-001…VER-012.

## v0.7.1 (2026-12-15)

- **Class 1.** The quantifier `{0,}` in a `pattern` means "zero or more", like `*`. Until now `X{0,}` matched only the
  empty string, so `[0-9]{0,}` rejected `1`: valid documents got `cvc-pattern-valid`, and a schema could be rejected
  when the value of a facet or a default was checked against such a pattern. `*`, `{1,}` and `{0,m}` were not affected.
  Every release from v0.1.0 to v0.7.0 has the defect (KI-17). The W3C suite does not detect it and the MF schemas do
  not use `{0,}`: every error of every in-scope W3C case and corpus document is unchanged (`TestDumpErrors`). Found on
  2026-12-14 by comparing the expressions with a second, independent engine. RE-002.
- **Class 0.** 24 h of fuzzing (K5) is met for this release: six coverage-guided fuzzers, 24 core-hours each
  (14 h 24 min × 3 processes on pgx1, linux/arm64, NVIDIA GB10, counting its 10 fast cores) on the v0.7.1 library
  code without failure; [docs/test-log.md](docs/test-log.md) starts with this release.
- **Class 0.** New known issue KI-18: matching a `pattern` with a quantifier in the thousands against a value about as
  long is slow (`[0-9]{1,100000}` on 60,000 digits: 42 s); verdicts are correct. Documentation only.

## v0.7.0 (2026-12-07)

- **Class 2.** A `pattern` whose regular expression would compile to more than about one million RE2 instructions
  after expanding quantifiers is rejected with `regex-too-large`. Until now the limit was 1 MiB of translated text,
  which let a 30-character pattern such as `((0|000|000|000{1111117}){73})` take 10 GB of memory and several
  seconds to compile, also through `xsd.Compile` (KI-15). Patterns that compiled to between 1 and about 4 million
  instructions, such as `(ab){0,999990}`, compiled before and are now rejected; none of the W3C suite or the MF
  schemas comes near the limit (largest about 2,000). Found by fuzzing with coverage instrumentation on 2026-12-03.
  RE-011.
- **Class 0.** 24 h of fuzzing (K5) is met for this release: six coverage-guided fuzzers, 24 core-hours each
  (12 h × 2 processes on an Apple M5 Pro) on the v0.7.0 library code without failure (docs/fuzzing.md); known
  issue KI-4 is closed. Correction: the 24 h campaign on the v0.6.0 code (`72166c9`), recorded on `main` on
  2026-12-03 as meeting K5, ran test binaries without coverage instrumentation, like every campaign before it, so
  it does not count; the instrumented campaigns found KI-14, KI-15 and KI-16. `tools/fuzz -pack` builds
  instrumented binaries and `tools/evidence` does not count runs marked "bez instrumentacji" (EVD-003).
- **Class 1.** The canonical form of a `duration` with very large fields stays within the documented limit of 15
  digits per field, so it can be read back: more than 999999999999999 days are written as seconds only
  (`PT100000000000000000000S` gave `P1157407407407407DT9H46M40S`, which goxsdgo itself rejected), and more years
  than the limit leave the rest in months. Only values beyond about 2.7 · 10^12 years are affected; which literals
  are valid is unchanged. Found by fuzzing with coverage instrumentation on 2026-12-03 (KI-14). DT-018.
- **Class 1.** Date arithmetic skips the year 0000, which XSD 1.0 does not have (`-0001` is the year before `0001`,
  Part 2, 3.2.7): a `dateTime` with a time zone, `24:00:00` or a `date` whose time zone moves it across that boundary
  got a canonical form in year `0000`, which goxsdgo itself rejected, and compared unequal to the same instant
  written in UTC. Now `0001-01-01T00:00:00+10:00` is `-0001-12-31T14:00:00Z`, and `-0001-12-31T23:59:59Z` is one
  second before `0001-01-01T00:00:00Z`. Only values within a day of 1 January 0001 change; which literals are
  valid is unchanged. Found by fuzzing with coverage instrumentation on 2026-12-05 (KI-16). DT-008.

## v0.6.0 (2026-11-28)

- **Class 3.** goxsdgo needs **Go 1.26** (until v0.5.0: Go 1.22), because the XML reader goxmlgo v0.5.0 needs it
  (ADR 0015). Programs on Go 1.22–1.25 stay on goxsdgo v0.5.0.
- **Class 2.** The XML reader is goxmlgo v0.5.0 (was v0.2.0). Validation results are unchanged: every error of every
  in-scope W3C case and corpus document is byte for byte the same (`TestDumpErrors`), K1–K3 and all ratchets
  unchanged ([docs/results/goxmlgo-v0.5.0/](docs/results/goxmlgo-v0.5.0/README.md)). Of the reader's changes since
  v0.2.0, two do not reach the validator: a reference to an entity that gives no character no longer produces an
  empty text token, which the validator never counted (`TestEmptyEntityText`, VAL-007), and a declaration
  `xmlns:xml` is listed among the declarations of its element, which binds the same namespace as before
  (`TestXMLPrefixDeclared`, SCH-001, VAL-013).
- **Class 2.** New limit `DocumentLimits.MaxNamespaces`: at most 256 namespace declarations in scope at one time by
  default (goxmlgo's `Limits.MaxNamespaces`), beyond that validation ends with `ErrLimit` and the code
  `limit-namespaces` (new in the catalogue, `docs/errors.md`). A document with more declarations in scope, accepted
  until v0.5.0, is rejected unless the limit is raised or turned off with a negative value; a schema document over
  the limit gives `sfs-not-well-formed`. SAFE-001, DET-002. `goxsdgo/xmlreader` gains the constant
  `CodeLimitNamespaces` for programs written for v0.3.0 (XML-020).
- **Class 0.** Delegated requirements XML-001 to XML-018 and DT-019 point to goxmlgo v0.5.0.

## v0.5.0 (2026-11-27)

- **Class 2.** The XML reader comes from the module [goxmlgo](https://github.com/polestorm/goxmlgo) v0.2.0, the
  reader split out of goxsdgo (ADR 0014). It is the only dependency of goxsdgo, and it has no dependencies and no
  cgo of its own. Validation behaviour is unchanged: every error of every in-scope W3C case and corpus document is
  byte for byte the same (`TestDumpErrors`), K1–K3 and all ratchets unchanged. Validation is 13–17% faster
  ([docs/results/goxmlgo-switch/](docs/results/goxmlgo-switch/README.md)). Requirements XML-001 to XML-018 and
  DT-019 are delegated to goxmlgo (same IDs there, checked by `TestRequirementsCovered`); the reader's tests,
  W3C XML Conformance results, `FuzzReader` and the comparison with `encoding/xml` moved there. The error catalogue
  keeps the reader's codes, marked with their source (`docs/errors.md`); `limit-elements` and `usage-skip` of
  goxmlgo are not in it, because goxsdgo never sets `MaxElements` or calls `Skip`.
- **Class 2.** `goxsdgo/xmlreader` is deprecated: it keeps type aliases of `goxmlgo/xmlreader` and the constants and
  functions of v0.3.0, so programs written for it compile unchanged and its types are the goxmlgo types (an error
  matches `*xmlreader.Error` from either import path in `errors.As`); goxmlgo's additions (`Skip`, `Reset`,
  `Limits.MaxElements`, `Token.Namespaces`, `NamespaceScope`, `TokenReader`, `Declaration`) are reached through the
  aliases. New code should import `github.com/polestorm/goxmlgo/xmlreader`. XML-020.
- **Class 0.** The W3C XML Conformance suite is no longer fetched (`w3c-xmlconf` removed from
  `testdata/sources.json`); the evidence package lists the dependencies with their `go.sum` hashes and marks
  delegated requirements.

## v0.4.1 (2026-11-26)

- **Class 1.** `xmlreader` (and so `xsd.Set.Validate`, which reads documents with it): input that arrives in small
  reads (`iotest.OneByteReader`, a small first network packet) made the XML declaration panic ("slice bounds out of
  range") or fail with a false `xml-decl`; a very short document with white space before `?>`, such as
  `<?xml version="1.0" ?><a/>`, was rejected with `xml-eof` even in one read; a disallowed ASCII character right
  after a name gave `xml-syntax` or `xml-char` depending on where a read ended. Affected: v0.1.0 to v0.4.0 (the
  reader was internal before v0.2.0). Known issue KI-13, closed. New requirement XML-019: the result does not depend
  on how the input is split into reads (`TestChunkedInput`, `TestXMLDeclSmallDocument`, `TestValidateChunkedInput`,
  and a new `FuzzReader` invariant). On the W3C XML Conformance suite read in one piece the token stream and errors
  are unchanged (1725 / 1727); the only change in the whole suite is the out-of-scope external entity
  `ibm/xml-1.1/valid/P03/ibm03v09.ent` (`xml-eof 1:20` becomes `xml-decl 1:21`). Validation errors on the W3C XSD
  suite and the MF corpus are byte for byte the same. Found while extracting the reader to goxmlgo.
- **Class 0.** Two fuzz-test invariants corrected after the Synology campaign (docs/fuzzing.md): `FuzzLexical`
  accepts the XSD 1.0 2e inconsistency for `time` across midnight (new known issue KI-12, behaviour unchanged),
  `FuzzRegexTranslate` allows 60 s instead of 2 s of wall time on slow or busy hardware. Library code unchanged.

## v0.4.0 (2026-11-26)

- **Class 2.** `Config.Resolve`, `SchemaRef`, `MaxResolvedSize`: schema documents the library cannot find in
  `Locations` or `fsys` are asked from a function the caller supplies, in the same loading pass, recursively.
  SCH-022; SCH-004 changed (documents come from `fsys` or `Config.Resolve`). Without `Resolve` nothing changes.
- **Class 2.** `Set.Documents()`: every schema document a set was compiled from, with its name, URL, source, size
  and SHA-256. SCH-023.
- **Class 2.** New package `xsd/resolve`: a resolver with a local directory, a cache directory and downloads only
  with `Options.Network`, from allowed hosts. SCH-024. The package `xsd` does not import it and has no network code.
- **Class 0.** Unused code removed and test literals escaped (staticcheck); no change of behaviour.
- **Class 0.** Validation dossier: this changelog, [docs/known-issues.md](docs/known-issues.md),
  [docs/design.md](docs/design.md), [docs/risk.md](docs/risk.md); release artifacts (test report, traceability,
  coverage, staticcheck, govulncheck, SBOM, environment) attached to every release by CI.

## v0.3.0 (2026-11-26)

- **Class 2.** `xmlreader.Attr.Type`: the attribute type declared in the internal DTD subset (`CDATA`, `ID`,
  `IDREF`, …, the [attribute type] values of the XML Information Set), also for attributes added from a default
  value; empty without a declaration. XML-018. Existing code is not affected.

## v0.2.0 (2026-11-26)

- **Class 2.** The XML reader is a public package, `xmlreader` (before: `internal/xmlreader`), with English API
  documentation and examples; the reader's behaviour is unchanged. XML-001 to XML-017. Comparison with
  `encoding/xml`: [xmlreader/README.md](xmlreader/README.md).

## v0.1.1 (2026-11-26)

- **Class 0.** Timing tests for linear growth are stable on CI machines (no garbage collection during the timed
  runs, up to three tries). CI comment on MF schemas updated. The library code is the same as in v0.1.0.

## v0.1.0 (2026-11-26)

- First public release: XSD 1.0 Second Edition, Structures and Datatypes. State of the acceptance criteria:
  [docs/evidence.md](docs/evidence.md).
