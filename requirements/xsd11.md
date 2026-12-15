# Wymagania: tryb XSD 1.1

Źródło: W3C XML Schema Definition Language (XSD) 1.1, część 1 (Structures) i część 2 (Datatypes), rekomendacje
z 2012-04-05, zwłaszcza dodatek G (zmiany względem 1.0). Decyzje: `docs/adr/0016-xsd11-scope-and-stages.md`.
Kod: `xsd.Config.Version`, `internal/schema/xsd11.go` i reguły zależne od `Config.XSD11` w `internal/schema`,
`internal/validate`, `internal/regex`. Wymagania dotyczą wyłącznie trybu `Version11`; tryb domyślny `Version10`
działa według wymagań z pozostałych plików i kryteriów K1–K9.

| Id | Wymaganie |
|---|---|
| VER-001 | `Config.Version` wybiera rekomendację: zero (`Version10`) to XSD 1.0 Second Edition, `Version11` to XSD 1.1; zestaw W3C w trybie 1.1 (żetony `1.1` i `full-xpath-in-CTA`) ma osobną zapadkę `testdata/w3c/xsdtests-1.1.ratchet`, a tryb 1.0 nie zmienia wyniku. |
| VER-002 | W trybie `Version11` konstrukcja XSD 1.1 bez implementacji (asercje, alternatywy typów, `xs:override`, `xs:openContent`, `xs:defaultOpenContent`, atrybuty `vc:`, `defaultAttributes`, `xpathDefaultNamespace`, `notQName`, `notNamespace`, `inheritable`, lokalny `targetNamespace`, typ `xs:error`) kończy kompilację błędem `unsupported-xsd11` opakowującym `errors.ErrUnsupported`, a nie werdyktem; zawartość `xs:appinfo` i `xs:documentation` nie jest sprawdzana. |
| VER-003 | Wzorce według części 2 XSD 1.1 (G.4.2.3, G.4.2.4): `-` po pojedynczym znaku grupy zaczyna przedział tylko przed znakiem innym niż `-`, `[` i `]`, w przeciwnym razie jest zwykłym znakiem; przedział z nieucieczonym `-` na końcu to błąd; nieznana nazwa bloku pasująca do `Is[a-zA-Z0-9-]+` oznacza w `\p{}` i `\P{}` zbiór wszystkich znaków. |
| VER-004 | ID według XSD 1.1 (3.17.5.2, G.1.7): atrybut i element typu ID mogą mieć wartość domyślną i stałą; typ może mieć kilka atrybutów ID, także przez symbol wieloznaczny; atrybut ID wiąże wartość ze swoim elementem, element typu ID z rodzicem, a `cvc-id.2` zgłaszamy dopiero przy wiązaniu z dwoma różnymi elementami; ID w treści korzenia nie wiąże żadnego elementu i nie trafia do tabeli ID/IDREF; reguły ID, IDREF, ENTITY obejmują członka unii (także w liście), który przyjął wartość. |
| VER-005 | Cykl odwołań między grupami atrybutów nie jest błędem (3.6.2); każda grupa na cyklu ma użycia atrybutów i symbol wieloznaczny wszystkich grup cyklu. |
| VER-006 | Unique Particle Attribution według 3.8.6.4: cząstka elementu może konkurować z symbolem wieloznacznym (dwa elementy ani dwa symbole nie mogą); element pasujący do obu przypisujemy cząstce elementu. |
| VER-007 | `src-attribute.5`: deklaracja atrybutu z `fixed` nie może mieć `use="prohibited"`. |
| VER-008 | `xs:anySimpleType` nie jest członkiem unii ani typem elementu listy (`st-props-correct.1`, 3.16.1) i nie jest bazą restrykcji treści prostej typu złożonego (`cos-st-restricts.1.1`, 3.4.2.2). |
| VER-009 | Rozszerzenie przez `complexContent` typu z treścią prostą jest błędem także wtedy, gdy rozszerzenie nie dodaje treści (3.4.2.3.3 punkt 4.2.1, `cos-ct-extends.1.4`). |
| VER-010 | `xsi:schemaLocation` dla przestrzeni nazw, której element albo atrybut już wystąpił, nie jest błędem (dodatek G.1). |
| VER-011 | Odwołanie do przestrzeni `http://www.w3.org/2001/XMLSchema-instance` nie wymaga `xs:import` (dodatek G.1). |
| VER-012 | Typy nazw (`Name`, `NCName`, `QName`, `ID`…) i klasy `\i`, `\c` we wzorcach idą za XML 1.0 Fifth Edition niezależnie od `Config.NameRules` (część 2 XSD 1.1, 1.3; XML 1.1 nie obsługujemy). |
| VER-013 | Przestrzenie leksykalne według części 2 XSD 1.1: `float` i `double` przyjmują `+INF` (3.3.5); `anyURI` przyjmuje każdy napis (3.3.17); daty i czasy przyjmują rok `0000` i liczą lata astronomicznie: `0000` to 1 p.n.e., `-0001` to 2 p.n.e. (3.3.7, D.3.1); wartości `time` ze strefą porównujemy na osi czasu względem stałej daty, bez zawijania doby (3.3.8), także w ograniczeniach tożsamości. Wartości aspektów i wartości domyślne w schemacie podlegają tym samym regułom. |
| VER-014 | Typy wbudowane XSD 1.1 (część 2, 3.2.2, 3.4.26–3.4.28): `anyAtomicType`, `dateTimeStamp` (`explicitTimezone="required"`, stały), `dayTimeDuration` (wzorzec `[^YM]*[DT].*`) i `yearMonthDuration` (wzorzec `[^DT]*`), widoczne w schemacie i w `xsi:type` tylko w trybie `Version11`; `anyAtomicType` nie jest bazą restrykcji użytkownika, członkiem unii ani typem elementu listy, a każdy typ atomowy jest z niego wyprowadzony. Aspekt `explicitTimezone` (4.3.14) z wartościami `optional`, `required`, `prohibited` stosuje się do `dateTime`, `time`, `date` i typów `g*`; naruszenie to `cvc-explicitTimezone-valid`, zmiana wartości `required` albo `prohibited` z typu bazowego to `timezone-valid-restriction`. Atrybut `final` typu prostego przyjmuje też `extension` (3.16.2). `precisionDecimal` nie należy do rekomendacji i jest nieznanym typem. |
