# 0017 XPath limits per document: memory of one evaluation, steps of all evaluations

Status: accepted · 2026-12-30 (the owner's decision to move the module `xsd11` to goxpath3go v0.3.0); released in v0.9.0
(2026-12-31)

## Context

In XSD 1.1 mode (ADR 0016) assertions, assertion facets and the tests of type alternatives are XPath expressions
from the schema, evaluated on parts of the document. Up to v0.8.0 each evaluation was limited on its own:
`DocumentLimits.MaxXPathSteps` (default 20,000,000 steps), and the engine's defaults for the length of a sequence
and of a string. Two gaps were left:

- **Time per document.** The step limit applied to one evaluation, and a document evaluates an assertion once for
  every element of an asserted type. The number of evaluations grows with the document, so a document of many
  small elements could take the step limit many times over. Measured on 2026-12-30 (Apple M4, goxpath3go v0.2.0,
  through `xsd.Set.Validate`): one evaluation that reaches 20,000,000 steps takes about 0.7 s, so 10,000 such
  elements would take about two hours, linear in the document but with a very large factor.
- **Memory of one evaluation.** Sequence and string limits bound single values, not their sum; an expression can
  build many values below each limit.

goxpath3go v0.3.0 (signed tag, 2026-12-30) adds `EvalOptions.MaxMemory`, an estimate of the memory of the values an
evaluation creates (its ADR 0011 suggests 64 MiB for untrusted expressions), and `Budget`, which several evaluations
share (its ADR 0013). The session of goxpath3go recommended both for goxsdgo.

## Decision

1. `DocumentLimits.MaxXPathMemory` limits the memory estimate of one evaluation; default 64 MiB.
2. `DocumentLimits.MaxXPathDocumentSteps` limits the steps of all evaluations of one document together
   (assertions, assertion facets, type alternatives); default 1,000,000,000, about 30 s of evaluation at the speed
   measured above. Each document starts with a full budget; `MaxXPathSteps` still limits each evaluation.
3. Zero means the default and a negative value no limit, as for the other fields of `DocumentLimits`. Exceeding a
   limit ends validation with `ErrLimit`, not with a verdict on the document.
4. The interface `xsd/xpath` carries both to the engine: `Limits.MaxMemory` and `Limits.Budget` (`*xpath.Budget`,
   the steps left for the document, which the engine decreases). The fields are additions; an engine that ignores
   them keeps working without these two limits.
5. The module `xsd11` gives each evaluation a goxpath3go budget of its own with the limits of that evaluation and
   with no more steps than are left for the document, and charges the document with the steps the budget counted.
   A goxpath3go budget cannot be combined with limits of the evaluation itself, so one shared goxpath3go budget for
   the whole document would lose the limit per evaluation.

## Consequences

- A legitimate document with very many asserted elements may reach the budget of the document; the caller raises
  `MaxXPathDocumentSteps` or turns it off with a negative value.
- The memory limit is an estimate from the sizes of values, not the heap: the same document and schema give the same
  result on every run (determinism, ADR 0001).
- XSD 1.0 mode and schemas without XPath are not affected.

## Addendum (2027-01-01): size of expressions

goxpath3go v0.4.0 (its ADR 0015) refuses at compilation an expression with more than 100,000 links of chains
(`MaxExprLinks`). The module
`xsd11` reports that refusal like any other static error of the expression: the schema is rejected with the code of
the construct (VER-042). The limit is not configurable through `xsd.DocumentLimits`: it applies to the schema, which
is compiled once, and no ordinary assertion comes close to it.

