# 0016 XSD 1.1: zakres, etapy i moduł XPath

Status: **przyjęta** · 2026-12-15 (zlecenie właściciela: „napisz szkic ADR i zrób próbę z goxpath3go”; decyzje
właściciela z 2026-12-15 w pytaniach 1–5 na końcu). Zmienia ADR 0001 (zakres: XSD 1.1 jako tryb opcjonalny)
i uzupełnia ADR 0014: moduł główny dalej zależy tylko od goxmlgo, a goxpath3go i goregexgo wymaga tylko osobny
moduł `xsd11` (pkt 3, decyzja właściciela z 2026-12-15).

## Kontekst

goxsdgo waliduje według XSD 1.0 Second Edition (ADR 0001). XSD 1.1 (REC 2012-04-05) jest w większości
nadzbiorem 1.0, ale nie ścisłym:

- **dochodzi**: asercje `xs:assert` i faseta `xs:assertion` (XPath 2.0), warunkowe przypisanie typu
  `xs:alternative` (XPath 2.0, wymagany podzbiór z §3.12.6), `xs:override`, `xs:openContent`,
  `defaultAttributes`, wieloznaczniki `notQName`/`notNamespace`, atrybuty dziedziczone, `xs:all` z licznościami
  i grupami, `targetNamespace` w deklaracjach lokalnych, `vc:minVersion`/`vc:maxVersion`, `xs:error`, nowe typy
  (`dateTimeStamp`, `dayTimeDuration`, `yearMonthDuration`, `anyAtomicType`) i faseta `explicitTimezone`;
- **zmienia się**: złagodzone UPA (element wygrywa z wieloznacznikiem), wyprowadzanie przez ograniczenie
  zdefiniowane semantycznie, rok `0000` poprawny, luźniejsze `anyURI`, ID z wartością domyślną, zgodność
  atrybutów `mixed`, „Element Declarations Consistent” obejmuje tabele typów; `xs:redefine` jest przestarzałe.

Rekomendacja wiąże asercje i alternatywy z XPath 2.0 (§1.4); nowszych wersji nie przewiduje. Wyrażenie widzi
tylko składniki wbudowane (§3.13.6.2, pkt 2.2.5), więc typ użytkownika nie jest w nim obserwowalny. Korzeniem
drzewa jest element bez rodzica, nie węzeł dokumentu (§3.13.4.1 pkt 1.3; dodatek G, zgłoszenie 12127). Sam
oceniany element ma adnotację `xs:anyType` i wartość `xs:untypedAtomic` (nie jest jeszcze w pełni zwalidowany),
jego potomkowie są typowani normalnie, a wartość typowana treści prostej idzie przez `$value` (§3.13.4.1 pkt
2.3). W alternatywach węzły nie mają typów (§3.12.4), a błąd oceny znaczy „fałsz”; w asercjach błąd znaczy
„niespełniona”.

### Moduł XPath: goxpath3go

`github.com/polestorm/goxpath3go` (publiczny od 2026-12-15, bez tagu, wydanie v0.1.0 po kampanii fuzzingu).
Commit `1defa11` ma wszystko, czego potrzebuje XSD 1.1 (jego ADR 0007, decyzja właściciela z 2026-12-15):
`Language: LanguageXPath20` i `LanguageXSDTypeAlternative` (podzbiór z §3.12.6, poza nim kod `xpath3-subset`),
`BuildOptions.ElementRoot`, typy z walidacji (`Builder.SetElementType`, `SetAttributeType`, `NodeType`),
`EvaluateBool`, `IsLimit`, limity drzewa (`MaxNodes`, `MaxDepth`, `MaxText`) i oceny (`MaxSteps`, `MaxSequence`,
`MaxStringLength`). Uwagi sesji XSD do API (12 punktów, 2026-12-15) są w tym commicie załatwione albo opisane.

## Pomiar 2026-12-15

Kod goxsdgo `bb91169` (v0.7.1), zestaw W3C `7bc3365c` (`testdata/sources.json`), goxpath3go `1defa11`
(pseudowersja `v0.0.0-20261215180458-1defa1182e10`), Apple M4, zasilacz, obciążenie ok. 2–3. Próba w kopii
roboczej poza repozytorium; kod próby nie jest w repozytorium, więc liczby z tej sekcji trzeba będzie powtórzyć
na kodzie z etapu 4 tym samym testem.

**Ile przypadków dotyczy 1.1.** Przy żetonach `1.1`, `full-xpath-in-CTA`, `restricted-xpath-in-CTA` objętych
zakresem jest 41 629 przypadków: 39 408 wspólnych z 1.0 (z nich 81 ma dla 1.1 inny oczekiwany wynik) i 2 221
tylko dla 1.1. Podział 2 221 według konstrukcji w dokumentach schematu i dokumentu (dopasowanie tekstu, więc
przybliżone; klasy rozłączne): z XPath (assert, assertion, alternative, także w połączeniu z innymi) 466;
`notQName`/`notNamespace` 255; nowe typy i `explicitTimezone` 247; `openContent` 118 (+8 z `notQName`);
`override` 82 (+8 z `defaultAttributes`); `defaultAttributes` 41; `vc:` 25; lokalny `targetNamespace` 11; bez
rozpoznanej konstrukcji 960 (głównie zmienione reguły: UPA, ograniczanie typów, ID, wieloznaczniki w `xs:all`).

**Stan obecny (goxsdgo `bb91169`, bez zmian).** 39 950 / 41 629 według oczekiwań 1.1. Przypadki z XPath:
asercje 3 / 184, fasety 0 / 83, alternatywy 13 / 69 (te, które przechodzą, to schematy błędne z innego powodu).

**Próba: asercje, fasety assertion i alternatywy na goxpath3go.** Ok. 600 wierszy w kopii roboczej (bez testów):
- schemat: przy `Config.XSD11` elementy `xs:assert`, `xs:assertion`, `xs:alternative` i atrybut
  `xpathDefaultNamespace` są zdejmowane z drzewa przed kontrolą według schematu dla schematów i kompilowane
  po zbudowaniu składnika (asercje dziedziczone z typu bazowego, alternatywa z typem nazwanym, anonimowym albo
  `xs:error`, kontrola wyprowadzenia typu alternatywy);
- walidacja: alternatywa wybiera typ przed `xsi:type` (drzewo z elementu i jego atrybutów, bez typów); element,
  którego typ ma asercje, i jego potomkowie są zapisywani w pamięci z typami i wartościami typowanymi (najbliższy
  typ wbudowany, listy, unie z uwzględnieniem asercji składowych), a na końcu elementu drzewo trafia do
  `Builder` z `ElementRoot`; fasety assertion są sprawdzane dla wartości elementów i atrybutów.

Wynik (ten sam test, oczekiwania 1.1):

| Klasa przypadków | przed | próba |
|---|---|---|
| tylko `xs:assert` | 3 / 184 | 181 / 184 |
| tylko faseta `xs:assertion` | 0 / 83 | 80 / 83 |
| tylko `xs:alternative` | 13 / 69 | 62 / 69 |
| `xs:alternative` + `xs:error` | 0 / 9 | 9 / 9 |
| assert + assertion, assert + alternative (+ `xs:error`) | 0 / 16 | 16 / 16 |
| wspólne z 1.0 | 39 273 / 39 327 | 39 273 / 39 327 |
| wszystkie | 39 950 / 41 629 | 40 311 / 41 629 |

Żaden przypadek w klasach z XPath nie zawodzi z powodu goxpath3go. Pozostałe błędy w tych klasach mają przyczynę
poza XPath:
- reguła „Element Declarations Consistent” z tabelami typów (`cta9009err`, `cta9010err`, `wild078`, `wild079`,
  `wild081`);
- `vc:` (`vc007`, `vc901`);
- złagodzone UPA (`s3_12v09`, `s3_12ii04`);
- ID z wartością domyślną (`s3_3_4ii24`);
- prawdopodobnie zgodność atrybutów `mixed` (`complex002`);
- atrybuty dziedziczone (`typeAlternatives_004`).

Przy pierwszym przebiegu zawiodło jeszcze 10 przypadków z błędów po naszej stronie, poprawionych w próbie: brak
deklaracji przestrzeni nazw w drzewie (`in-scope-prefixes`, `resolve-QName`), typowany zamiast nietypowanego
element oceniany i wybór składowej unii bez jej asercji.

Pozostałe testy repozytorium w kopii z próbą przechodzą, poza `TestRequirementsCovered`: goxpath3go wymaga
goxmlgo v0.6.0, więc zależność podbija goxmlgo z v0.5.0 (wymagania delegowane wskazują v0.5.0).

**Koszt.** Dokument syntetyczny: 100 000 elementów `item` z trzema atrybutami i trzema dziećmi `x`
(400 001 elementów, 8,3 MB), mediana z 7 przebiegów walidacji w jednym procesie (`TestPerf11` w próbie):

| Schemat | mediana | budowa drzew | ocena | udział budowy i oceny |
|---|---|---|---|---|
| bez konstrukcji 1.1 | 256 ms | — | — | — |
| `xs:alternative` na `item` | 335 ms | 27 ms (100 000) | 25 ms (100 000) | 16% |
| `xs:assert` na typie `item` (`@a lt @b and count(x) le 10 and sum(x) ge 0`) | 585 ms | 95 ms | 92 ms | 32% |
| oba | 653 ms | 121 ms (200 000) | 116 ms (200 000) | 36% |

Asercja na każdym z 100 000 elementów wydłuża walidację ok. 2,3 raza. Budowa drzewa i ocena dają razem ok. 60%
narzutu; resztę daje zapis poddrzewa po naszej stronie (węzły, wartości typowane, deklaracje przestrzeni
nazw), który w próbie nie był optymalizowany. Schematy MF nie mają konstrukcji 1.1, więc walidacji JPK to nie
dotyczy: bez `Config.XSD11` ścieżka jest taka jak dziś.

## Pomiar 2026-12-16 (powtórzenie kosztu na kodzie etapu 11.4)

Kod goxsdgo `502e244` (krok 3 etapu 11.4), moduł `xsd11` na goxpath3go v0.1.0, Go 1.26.6, Apple M4 (darwin/arm64),
zasilacz, obciążenie ok. 3,9–4,4 (inne sesje). Kod próby z 2026-12-15 nie trafił do repozytorium, więc dokument
i schematy odtwarza z opisu wyżej `BenchmarkCost11` w module `xsd11` (`xsd11/cost_test.go`): 100 000 elementów
`item` z atrybutami `a`, `b`, `c` i trzema dziećmi `x` (400 001 elementów), ale 7 394 574 B zamiast 8,3 MB (inne
wartości atrybutów). Alternatywa: `@c = 'odd'` na deklaracji `item`; asercja na typie `item` jak w próbie. Polecenie:
`go -C xsd11 test -run '^$' -bench BenchmarkCost11 -benchtime 1x -count 7 .`, mediana z 7 przebiegów:

| Schemat | mediana | względem bez 1.1 | próba 2026-12-15 | przebiegi (ms) |
|---|---|---|---|---|
| bez konstrukcji 1.1 | 222,5 ms | 1 | 256 ms (1) | 228,4 223,4 221,9 221,2 223,8 222,5 221,5 |
| `xs:alternative` na `item` | 279,9 ms | 1,26 | 335 ms (1,31) | 280,8 280,4 280,3 279,6 279,2 279,3 279,9 |
| `xs:assert` na typie `item` | 520,6 ms | 2,34 | 585 ms (2,29) | 518,5 519,6 520,6 518,8 531,7 521,4 525,2 |
| oba | 578,2 ms | 2,60 | 653 ms (2,55) | 578,2 577,4 578,8 578,2 578,6 577,3 577,2 |

Proporcje są jak w próbie: alternatywa kosztuje ok. jednej czwartej, asercja na każdym z 100 000 elementów
wydłuża walidację ok. 2,3 raza. Zapisu poddrzewa po naszej stronie nie ma już (drzewo budujemy wprost
w `Builder` silnika podczas czytania), a koszt asercji jest podobny, więc większość narzutu to budowa drzewa
i ocena w goxpath3go. Podziału na budowę i ocenę ten pomiar nie robi.

## Decyzja

1. **Tryb wersji, domyślnie 1.0.** `Config.Version` (`Version10` domyślnie, `Version11`); w trybie 1.0
   konstrukcje 1.1 są błędem schematu jak dziś, w trybie 1.1 obowiązują reguły 1.1 także tam, gdzie zmieniają
   werdykt dla schematu 1.0. Bez przełącznika per dokument (`vc:` decyduje tylko o włączaniu fragmentów).
2. **Moduł XPath: goxpath3go**, od jego podpisanego tagu (v0.1.0). Przed tagiem tylko próby w kopii roboczej.
   Kod XPath nie powstaje w goxsdgo.
3. **Osobny moduł `xsd11`; rdzeń tylko z goxmlgo** (decyzja właściciela z 2026-12-15, zamiast pierwotnej
   propozycji „trzy moduły w `go.mod` biblioteki”). Powód: w próbie walidator importował goxpath3go wprost
   i program walidujący urósł z 3,45 MB do 4,85 MB (+1,4 MB, +41%; mały program z `xsd.Compile`
   i `ValidateDocument`, `go build -trimpath -ldflags="-s -w"`, darwin/arm64, goxsdgo `bb91169` i kopia z próbą,
   2026-12-15), także dla tych, którzy XSD 1.1 nie używają.
   - **Rdzeń** (moduł `github.com/polestorm/goxsdgo`: `xsd`, `internal/...`) nie importuje goxpath3go. Zna tylko
     mały interfejs oceny wyrażeń (kompilacja wyrażenia z kontekstem statycznym XSD, budowa drzewa elementu
     z typami, ocena do wartości logicznej z limitami), np. `xsd.XPathEngine`. Parsowanie i reguły XSD 1.1 bez
     XPath (etapy 11.1–11.3, 11.5) są w rdzeniu.
   - **Moduł `github.com/polestorm/goxsdgo/xsd11`** (katalog `xsd11/` z własnym `go.mod`) implementuje ten
     interfejs na goxpath3go. Dozwolone zależności: goxmlgo, goxpath3go i pośrednio goregexgo (w `go list -m all`
     przez goxpath3go, bez kodu w binarce bez znacznika budowania).
   - **Włączenie jawne**: `xsd.Config{Version: xsd.Version11, XPath: xsd11.XPath()}`, bez samorejestracji przez
     `import _`. Schemat z `xs:assert`, fasetą `assertion` albo `xs:alternative` bez podanego silnika XPath to
     błąd schematu ze stałym kodem (np. `xsd11-xpath-engine`), nigdy cicha akceptacja.
   - **`go.mod` rdzenia wymaga tylko goxmlgo**: reguła ADR 0014 i jej sprawdzenie w CI (`go list -m all`) zostają
     dla modułu głównego bez zmian; CI sprawdza osobno listę modułu `xsd11`. Osobna decyzja o goregexgo jako
     silniku wzorców rdzenia (KI-18) jest niezależna od tej.
   - **Test rozmiaru w CI**: program używający tylko rdzenia nie zawiera żadnego pakietu goxpath3go ani
     `goxmlgo/xmltree` i `goxmlgo/xmlwriter` (sprawdzenie listą pakietów zbudowanej binarki, np. `go version -m`
     albo `go list -deps`); rozmiar takiego programu jest zapisywany w `docs/testing.md` przy każdym etapie, żeby
     było widać przyrost z kodu 1.1 w rdzeniu (szacunek: do ok. 150 KB).
   - **Wersjonowanie**: moduł `xsd11` ma własne tagi (`xsd11/vX.Y.Z`, podpisane jak tagi główne), wydawane razem
     z rdzeniem w tych samych numerach; wpisy w `CHANGELOG.md` rdzenia z oznaczeniem modułu. W repozytorium
     moduł `xsd11` wymaga rdzenia przez `replace` tylko w CI i testach lokalnych, w wydaniu przez tag.
4. **Pamięć i czas (K5, K6).** Walidacja strumieniowa zostaje: buforujemy tylko poddrzewa elementów, których typ
   ma asercje, z limitem (`DocumentLimits`, nowe pole na liczbę węzłów i bajty poddrzewa asercji); przekroczenie
   to `ErrLimit`, nie werdykt. Ocena z limitami kroków, sekwencji i napisów goxpath3go, domyślnie 1 000 000 /
   10 000 / 1 MiB (propozycja XPATH3, do potwierdzenia pomiarem), zmienialnymi przez wywołującego; `IsLimit`
   daje `ErrLimit`. Gwarancja „plik 1 GB w < 64 MB” dotyczy schematów bez asercji; dla schematów z asercjami
   pamięć ogranicza limit poddrzewa.
5. **Kody błędów.** Nowe kody według reguł 1.1: `cvc-assertion`, `cvc-type-alternative` i `xs:error`
   (`cvc-elt` / `cvc-type.1` według tekstu), `cvc-facet-valid` z fasetą `assertion`, błędy schematu dla
   wyrażeń (`xpath-valid` §3.13.6.2) i dla nowych reguł składników. Wpis w `xsd/codes.go`, `docs/errors.md`
   i w `catalog.json` prywatnego modułu komunikatów (EN i PL), zanim odbiorca podbije wersję.
6. **Kryteria dla 1.1** (dopisane do ADR 0001 jako K1′, bez zmiany K1–K9 dla 1.0): zestaw W3C z żetonami 1.1
   ma osobną zapadkę `testdata/w3c/xsdtests-1.1.ratchet`; cel 100% przypadków objętych zakresem 1.1, każde
   wyłączenie w `docs/differences.md`. Żetony: `1.1` i `full-xpath-in-CTA` (pełny XPath 2.0 w alternatywach:
   goxpath3go daje kod podzbioru, a rekomendacja pozwala przyjąć więcej). Fuzzing
   (K5) dostaje schematy z asercjami i alternatywami w ziarnach `FuzzCompile` i `FuzzValidate`.
7. **Odniesienie zewnętrzne.** libxml2 nie obsługuje 1.1, więc K3 nie dotyczy trybu 1.1. Czarna skrzynka do
   porównań: Xerces-J 2.12 (wariant XSD 1.1, Apache 2.0); bez Saxon-EE (licencja). Kodu żadnego z nich nie czytamy (ADR 0002, `docs/provenance.md`).

## Etapy

Kolejność według liczby przypadków i zależności; każdy etap to osobna zmiana z wpisem w `CHANGELOG.md`,
pomiarem W3C (1.0 bez spadków, 1.1 w górę) i bez nowej kampanii fuzzingu aż do wydania.

| Etap | Zakres | Przypadki 1.1 (przybliżenie) | Zależy od |
|---|---|---|---|
| 11.1 | `Config.Version`, osobna zapadka 1.1, wspólne reguły zmienione w 1.1 (81 przypadków z innym oczekiwaniem, UPA, ID z wartością domyślną, `mixed`) | ok. 80 + część z 960 | — |
| 11.2 | typy i fasety: `dateTimeStamp`, `dayTimeDuration`, `yearMonthDuration`, `anyAtomicType`, `explicitTimezone`, rok `0000`, `anyURI` | ok. 250 | — |
| 11.3 | wieloznaczniki i treść: `notQName`/`notNamespace`, `openContent`, `defaultAttributes`, `xs:all` 1.1, `targetNamespace` lokalny, atrybuty dziedziczone | ok. 430 | — |
| 11.4 | interfejs XPath w rdzeniu, moduł `xsd11` na goxpath3go, test rozmiaru w CI; asercje, faseta assertion, alternatywy, `xs:error`, „Element Declarations Consistent” z tabelami typów | 466 | goxpath3go v0.1.0 (tag) |
| 11.5 | `xs:override`, `vc:`, semantyczne sprawdzanie ograniczenia typu złożonego | ok. 115 + część z 960 | — |
| 11.6 | wydanie z 1.1: kampania fuzzingu, porównanie z Xerces-J, dokumenty (README, `differences.md`, `known-issues.md`, KI-10) | — | 11.1–11.5 |

Etapy 11.1–11.3 i 11.5 nie potrzebują XPath i mogą iść przed tagiem goxpath3go.

### Stan etapów

- **11.1, zrobione 2026-12-15 (`b4d9b00`).** `Config.Version` (`Version10` domyślnie, `Version11`),
  `TestW3CSuite11` z zapadką `testdata/w3c/xsdtests-1.1.ratchet`, kod `unsupported-xsd11` dla konstrukcji 1.1 bez
  implementacji (`internal/schema/xsd11.go`), wymagania VER-001…012 (`requirements/xsd11.md`). Tryb 1.1:
  39 795 / 41 661 po samym przełączniku (konstrukcje bez implementacji odrzucone jako nieobsługiwane), 39 974 / 41 661
  po regułach zmienionych w 1.1 (+179): wzorce według G.4.2 (+36), ID z wartością domyślną i kilka atrybutów ID
  (+99), wiązanie ID z właścicielem (+6) i przez unie (+11), cykle grup atrybutów (+6), UPA element/wieloznacznik
  (+7), `anySimpleType` jako członek unii, element listy i baza treści prostej (+8), rozszerzenie treści prostej
  przez `complexContent` (+1), `src-attribute.5`, XSI bez importu (+8) i późne `xsi:schemaLocation` (+2 / −5:
  addB159, addB161, addB162, addB164, addB166 mają status `queried` i oczekiwanie z 1.0, a dodatek G.1 i błąd
  4078 mówią, że to nie błąd; `docs/differences.md`). Tryb 1.0 bez zmian (39 369 / 39 439), szybkość bez różnicy
  (`BenchmarkValidateJPK`, mediana z 4 przebiegów na przemian z HEAD: 372 i 371 ms). Z 81 wspólnych przypadków
  o innym oczekiwaniu w 1.1 zostały te z etapów 11.2 (`anyURI`, `+INF`, rok 0000), 11.3 (`xs:all`, unia
  wieloznaczników) i 11.5 (restrykcja semantyczna). `mixed` i przypadki z próby (complex002, s3_12v09, s3_12ii04,
  s3_3_4ii24) wymagają asercji albo alternatyw, więc przechodzą do 11.4. Do 11.3 dochodzi `ref` na `xs:key`,
  `xs:unique` i `xs:keyref` (nowa składnia 1.1, 24 przypadki).
- **11.2, zrobione 2026-12-15 (`4086b1f`).** Typy wbudowane `anyAtomicType`, `dateTimeStamp`,
  `dayTimeDuration`, `yearMonthDuration` (tylko w trybie 1.1, także dla `xsi:type`), aspekt `explicitTimezone`
  (kody `cvc-explicitTimezone-valid`, `timezone-valid-restriction`), `+INF`, `anyURI` jako dowolny napis, rok 0000
  z latami astronomicznymi (flaga na wartości daty, bo arytmetyka i porządek zależą od trybu), porównanie `time` na
  osi czasu bez zawijania doby (część 2, 3.3.8; zone206), `final="extension"` na typie prostym; wymagania VER-013,
  VER-014. Tryb 1.1: 40 252 / 41 661 (+278), tryb 1.0 bez zmian. `anyAtomicType` traktujemy jak `anySimpleType`
  tam, gdzie rekomendacja zabrania obu (baza restrykcji, członek unii, element listy); wspólne z 1.0 typy pierwotne
  mają w naszych komponentach bazę `anySimpleType`, więc wyprowadzenie z `anyAtomicType` sprawdzamy osobno (każdy
  typ atomowy). `precisionDecimal` nie należy do rekomendacji 1.1 i jest nieznanym typem (`src-resolve`), zgodnie
  z oczekiwaniami zestawu (simple069, 070, 081, 082). anyURI_a004 (zestaw oczekuje błędu, my przyjmujemy)
  zostaje jak w 1.0: rozbieżność opisana w `docs/differences.md` (ADR 0009, punkt 7), a w 1.1 tym bardziej, bo
  każdy napis jest poprawnym `anyURI`. Po wypchnięciu CI na Linuksie pokazał inny wynik niż macOS: wielkość liter
  we wskazówkach `xsi:schemaLocation` w przypadkach IBM ID. Test zestawu rozróżnia teraz wielkość liter na każdym
  systemie, a ID w treści korzenia nie wiąże w 1.1 żadnego elementu (3.17.5.2). Wynik: 40 258 / 41 661.
- **11.3, krok 1, zrobione 2026-12-16.** Symbole wieloznaczne 1.1: nowy rodzaj ograniczenia `NamespaceExcept`
  (not ze zbiorem przestrzeni) i {disallowed names} w `NamespaceConstraint`, tworzone tylko w trybie 1.1. Operacje
  na ograniczeniach w kształcie 1.0 zostały bez zmian; ograniczenie w kształcie 1.1 idzie do osobnych funkcji
  (`internal/schema/wildcard11.go`), więc tryb 1.0 nie może się zmienić. `##defined` sprawdza globalne deklaracje
  schematu w chwili walidacji, `##definedSibling` nazwy deklaracji z modelu treści typu (z członkami grup
  podstawienia, „implicitly contained”). Kody `src-wildcard` i `w-props-correct`; VER-015. Tryb 1.1: 40 504 / 41 661
  (+246), tryb 1.0 bez zmian, szybkość bez różnicy. Z przypadków ze schematami z `notQName` albo `notNamespace`
  zostało 13, wszystkie z `xs:any` w `xs:all` (krok 2) albo z `openContent` (krok 3).
- **11.3, krok 2, zrobione 2026-12-16.** `xs:all` z XSD 1.1: dopasowanie liczy dzieci każdej cząstki (licznik
  zamiast znacznika „użyta”, w 1.0 liczności są najwyżej 1, więc wynik się nie zmienia), symbole wieloznaczne
  dostają element, gdy cząstka elementu jest wyczerpana albo jej nie ma (element wygrywa z symbolem, jak w UPA
  z 11.1), zagnieżdżone grupy all są spłaszczane. Rozszerzenie all przez all według 3.4.2.3.3 (4.2.3.1–4.2.3.2)
  i Particle Valid (Extension) 3.1 (all313). Kody `cos-all-limited.1.3`, `cos-all-limited.2`,
  `cos-ct-extends.1.4.3.2.2.2`; VER-016. Tryb 1.1: 40 617 / 41 661 (+114, −1). wild069 przestał przechodzić: był
  zaliczony, bo `xs:any` w `xs:all` było błędem schematu, a właściwy powód to niepoprawna restrykcja, którą sprawdzi
  restrykcja semantyczna z 11.5. Z tej samej przyczyny nie przechodzi 16 innych przypadków z `xs:all`
  (all201–all237, wild049, wild050, particlesS002, schL5).
- **11.3, krok 3, zrobione 2026-12-16.** `openContent` i `defaultOpenContent` (3.4.2.3.3 punkty 5–6): rekord
  `OpenContent` w typie i w modelu treści; dopasowanie próbuje najpierw model, a element, którego model nie przyjmuje,
  daje symbolowi otwartej treści (3.4.4.3; w trybie suffix od tej chwili tylko jemu). Rozszerzenie dziedziczy
  otwartą treść bazy i łączy symbole (suma 1.1). Restrykcję sprawdzamy w przybliżeniu do 11.5: bez nowej otwartej
  treści, bez szerszego symbolu i słabszego `processContents`, bez zamiany suffix na interleave, chyba że model nie
  przyjmuje żadnego elementu (open020, open021). Schemat dla schematów 1.1 nie dopuszcza `notQName` w `xs:any`
  otwartej treści (typ `xs:wildcard`), ale opis składni odsyła do zwykłego `<any>`, a zestaw (s3_4_1ii04) go
  oczekuje; przyjmujemy go. Własny kod `src-ct-open-content` dla punktów 3 i 4 Complex Type Definition
  Representation OK (`src-ct.3` i `src-ct.4` znaczą w 1.0 co innego). Tryb 1.1: 40 793 / 41 661 (+176). Zostały
  open022 i complex018 (restrykcja semantyczna, 11.5) i open043 (`xs:override`).
- **11.3, krok 4, zrobione 2026-12-16.** `defaultAttributes` i `defaultAttributesApply` (3.4.2.4, 3.4.2.5): grupę
  rozwiązujemy raz na dokument schematu i doklejamy jej użycia i symbol wieloznaczny do typów złożonych tego
  dokumentu (bez powtórzeń, gdy typ wskazuje grupę także wprost). Tryb 1.1: 40 838 / 41 661 (+45). s3_4_2_4si03
  (IBM, 2010) oczekuje błędu cyklu grup atrybutów; XSD 1.1 cykl dopuszcza (G.1, nasz krok 11.2), więc przypadek
  zostaje niezaliczony jako błąd zestawu.
- **11.3, krok 5, zrobione 2026-12-16.** Lokalny `targetNamespace` (3.2.2.2, 3.3.2.3): przestrzeń z atrybutu
  zastępuje tę z `form`; `src-element.4` i `src-attribute.6` dla braku `name`, obecności `form` i obcej przestrzeni
  poza restrykcją typu innego niż `xs:anyType` (sprawdzamy przodków do najbliższego `complexType`). Deklaracja
  z obcą przestrzenią przechodzi przez zwykłe sprawdzenie restrykcji cząstek. Tryb 1.1: 40 871 / 41 661 (+33).
- **11.3, krok 6, zrobione 2026-12-16.** `inheritable` (3.2.2, 3.5.2): {inheritable} w deklaracji i użyciu
  atrybutu; restrykcja i redefinicja grupy atrybutów zachowują wartość bazy (3.4.6.3, punkt 3 z subsumpcją 5.3).
  Kody restrykcji atrybutów mają numerację 1.0, w której tego punktu nie ma, więc kod jest własny:
  `attribute-inheritable`. Zbiór atrybutów dziedziczonych (3.3.5.6) liczymy dopiero w 11.4, bo używają go tylko
  alternatywy typów i asercje; wszystkie 29 schematów zestawu z `inheritable` ich wymaga, więc wynik się nie zmienia.
- **11.3, krok 7, zrobione 2026-12-16; etap 11.3 zamknięty.** `ref` na `key`, `unique` i `keyref` (3.11.2): element
  dostaje ten sam komponent, który wskazuje `ref`; warunki 3.11.3 jako `src-identity-constraint.1`–`.5` (w 1.0 te
  same braki daje schemat dla schematów). `substitutionGroup` jako lista (3.3.2.2): pole `SubstitutionGroups`
  zastępuje pojedynczą głowę, grupy podstawienia liczymy z domknięcia grafu przynależności, a `substitutable` nie
  liczy już łańcucha sam (wołający go zna), żeby długi łańcuch nie dał czasu sześciennego. Tryb 1.1: 40 905 / 41 661
  (+34; cały etap 11.3: +647 od 40 258).
- **11.4, krok 1, zrobione 2026-12-16.** Kroki planu niżej (interfejs, schemat, walidacja, moduł, testy) robimy
  przekrojowo, konstrukcja po konstrukcji, bo tylko z silnikiem da się zmierzyć wynik: najpierw `xs:assert`, potem
  faseta `assertion`, alternatywy z `xs:error`. Interfejs to pakiet `xsd/xpath` (liść bez zależności, wzorem
  `database/sql/driver`), a nie typ w `xsd`, żeby `internal/schema` i `internal/validate` mogły go używać bez
  cyklu importów. Drzewo asercji budujemy na bieżąco, nie z bufora zdarzeń: każdy otwarty element z asercjami ma
  własne drzewo, a typ elementu dostaje ono przy jego końcu (`EndElement(NodeType)`), bo dopiero wtedy znamy
  wartość i ważność. Zagnieżdżone elementy z asercjami kopiują ten sam węzeł do kilku drzew, więc limit
  `MaxAssertionNodes` liczy wszystkie kopie razem (praca liniowa razy limit). Domyślne limity: 1 000 000 kopii
  węzłów, 16 MiB tekstu i 20 000 000 kroków jednej oceny (domyślne goxpath3go zamiast 1 000 000 z pkt 4, bo
  asercja na korzeniu dużego dokumentu dotyka każdego z miliona węzłów; sekwencja i napis z domyślnych
  goxpath3go). Wartości `dateTime` i `time` idą do silnika w postaci z dokumentu, bo `internal/datatypes`
  sprowadza je do UTC, a XDM zachowuje strefę. Tryb 1.1: 41 115 / 41 661 (+210); pozostałe przypadki `Assert`
  czekają na fasetę `assertion`, alternatywy albo `xs:error`.
- **11.4, krok 2, zrobione 2026-12-16.** Faseta `assertion` (część 2, 4.3.13): `internal/datatypes` dostaje
  funkcję sprawdzającą (`Type.SetAssertions`), wołaną po pozostałych aspektach i dziedziczoną z nimi przy
  restrykcji, więc faseta działa w elementach list i w wyborze aktywnego członka unii bez wiedzy pakietu
  o XPath. Reprezentację XDM (`schema.XDMValue`) liczy jedno miejsce dla fasety i dla drzew asercji.
  Przekroczenie limitu oceny oznacza błąd typu danych jako `Fatal`, żeby unia nie próbowała dalszych członków
  i walidator zgłosił `ErrLimit`. W schemacie przekroczenie limitu (wartość domyślna z asercją) daje dziś błąd
  schematu `cvc-assertions-valid`, nie `ErrLimit`. Tryb 1.1: 41 204 / 41 661 (+89).
- **11.4, krok 3, zrobione 2026-12-16.** Alternatywy typów (3.12) i `xs:error` (3.16.7.3). Tabela typów należy
  do deklaracji elementu; walidator wybiera typ przed `xsi:type` na drzewie z samym elementem, jego atrybutami
  i atrybutami dziedziczonymi (stos atrybutów `inheritable` otwartych elementów, najbliższy przodek wygrywa),
  błąd dynamiczny testu to fałsz. `xs:error` to unia bez członków (`datatypes.ErrorType`); element albo atrybut
  z tym typem jest zawsze błędny (`xs-error-type`, własny kod), także pusty z `xsi:nil`, bo 3.16.7.3 mówi
  „that item will be invalid”. Równoważność tabel (3.8.6.3) wykrywamy tylko w zakresie, który rekomendacja
  wymaga od każdego procesora: te same powiązania przestrzeni nazw, przestrzeń domyślna, adres bazowy,
  wyrażenie i typ. Odłożone: `fn:base-uri` w testach (`cta0021`, `cta0022`), bo walidator nie zna adresu
  dokumentu; wymaga opcji walidacji z adresem i rozszerzenia `xpath.Engine.NewTree`. Tryb 1.1:
  41 375 / 41 661 (+171).
- **11.4, krok 4, zrobione 2026-12-16.** Fuzzery `FuzzCompile11` i `FuzzValidate11` w module `xsd11` (niezmienniki
  jak w rdzeniu, mniejsze limity asercji, ziarna wpisane w kod i do 300 przypadków W3C 1.1 z asercjami albo
  alternatywami) oraz powtórzenie pomiaru kosztu (sekcja „Pomiar 2026-12-16”). Kampanię fuzzingu tych
  fuzzerów puszczamy przy wydaniu (11.6): zadanie z `mkjob.sh` buduje pakiety modułu głównego, a `xsd11` to
  osobny moduł z zależnością od goxpath3go, więc wymaga katalogu `vendor/` w tym module. Kod `cvc-type-alternative`
  z planu okazał się zbędny: wybór typu nie ma własnego błędu (błąd testu to fałsz), a `xs:error` ma `xs-error-type`.
- **11.4, krok 5, zrobione 2026-12-16.** `fn:base-uri`: nazwa dokumentu z `Set.ValidateDocument` jest adresem
  bazowym dokumentu; walidator liczy adres bazowy każdego elementu przez `xml:base` (tylko ze schematem z XPath)
  i podaje silnikowi adres rodzica korzenia drzewa (`xpath.TreeOptions.BaseURI`), a `xml:base` wewnątrz drzewa
  rozwija goxpath3go. Względna nazwa zostaje względna. Zostaje `cta0022`: XSD 1.1 (3.13.4.1, pkt 9–10) wymaga
  pustej domyślnej kolekcji, a goxpath3go v0.1.0 zgłasza dla `fn:collection()` błąd FODC0002; prośba o opcję
  wysłana sesji goxpath3go 2026-12-16. Tryb 1.1: 41 376 / 41 661 (+1).
- **11.5, krok 1, zrobione 2026-12-17.** Warunkowe włączanie (4.2.2, `internal/schema/vc.go`): zaraz po wczytaniu
  dokumentu schematu tryb 1.1 usuwa elementy z niepasującymi `vc:minVersion`/`vc:maxVersion` (V = 1.1, porównanie
  na napisie dziesiętnym, bez `math/big`, które dokładało 16,6 KB do programu), `vc:typeAvailable`/`vc:typeUnavailable`
  (typy wbudowane 1.1 z `xs:error` i `anyType`) i `vc:facetAvailable`/`vc:facetUnavailable`. `xs:assertion` jest
  aspektem obsługiwanym także bez silnika XPath: inaczej rdzeń bez silnika po cichu usuwałby asercję (vc024) zamiast
  zgłosić `xsd11-xpath-engine`. Złe wartości to `src-cip.1` i `src-cip.2`; element z błędną wartością zostaje. Atrybuty
  na elementach pominiętego przodka nie są sprawdzane. VER-028. Tryb 1.1: 41 446 / 41 661 (+70: wszystkie przypadki
  VC i ConditionalInclusion), tryb 1.0 bez zmian.
- **11.5, krok 2, zrobione 2026-12-17.** `xs:override` (4.2.5, dodatek F.2, `internal/schema/override.go`):
  przekształcenie na drzewie. Dokument wskazany przez override wczytujemy od nowa i podmieniamy w nim dzieci
  `xs:schema` i `xs:redefine` o tym samym rodzaju elementu i nazwie na kopie dzieci override, `xs:include` zamieniamy
  na override z tymi dziećmi, a w zagnieżdżonych override scalamy dzieci (pierwszeństwo ma zewnętrzny). Klucz
  wczytanego dokumentu to ścieżka, przestrzeń po kameleonie i podpis zestawu override (postać kanoniczna dzieci
  z przestrzeniami nazw w zasięgu), więc równoważne nadpisania dają jeden dokument, a cykl include/override się
  kończy. Kopia pamięta węzeł źródłowy: błąd wskazuje miejsce w dokumencie z override, a niezmieniony komponent
  wczytany dwa razy (dokument i jego wersja po override) nie jest duplikatem (to samo miejsce źródłowe i ta sama
  przestrzeń). Dwie decyzje z zestawu W3C: odwołanie w kopii może wskazywać przestrzeń zaimportowaną w dokumencie
  z override (over029, błąd W3C 17574; ściśle według F.2 i 3.17.6.2 punkt 4 byłby to `src-resolve`), a dokument
  z `role="overridden"` w metadanych zestawu nie jest podawany procesorowi wprost (czytnik `internal/w3c`;
  dwa przypadki IBM defaultAttributesApply, które inaczej miałyby dwa komplety komponentów). Kody `src-override.1`
  i `src-override.2`. W trybie 1.1 nie ma już konstrukcji `unsupported-xsd11` (mechanizm zostaje z pustymi listami).
  VER-002, VER-029. Tryb 1.1: 41 541 / 41 661 (+95: wszystkie przypadki Override i dwa IBM), tryb 1.0 bez zmian.
- **11.5, krok 3, zrobione 2026-12-17.** Restrykcja treści elementowej według znaczenia (3.4.6.4,
  `internal/schema/semantic.go`). Po skompilowaniu modeli wszystkich typów przeszukujemy wszerz pary stanów
  dopasowania (`Matcher`) restrykcji R i bazy B. Alfabet to nazwy deklaracji z obu modeli, nazwy z `notQName`,
  przy `##defined` nazwy deklaracji globalnych, a do tego po jednej nazwie zastępczej (nie-NCName) na każdą
  wymienioną przestrzeń nazw, na brak przestrzeni i na przestrzeń spoza wszystkich: nazwy z jednej klasy
  zachowują się w obu modelach tak samo. Naruszeniem jest stan, w którym R przyjmuje ciąg, a B nie, albo krok,
  w którym wiązanie B nie obejmuje wiązania R. Oba liczą się tylko wtedy, gdy R może z tego miejsca dojść do
  ciągu poprawnego (s3_4_1v05: otwarta treść suffix przed wymaganymi elementami). Licznik grupy all z
  `maxOccurs="unbounded"` w kluczu stanu ograniczamy do `minOccurs` (all237). Po 20 000 parach stanów
  rozstrzygają reguły cząstek z 1.0 razem z dotychczasowymi przybliżonymi regułami otwartej treści. To samo
  dzieje się przy przepełnieniu konfiguracji dopasowania. Odstępstwo od tekstu: punkt 3 definicji
  „subsumes” wymienia tylko „oba strict”, a my uznajemy też, że `strict` w bazie obejmuje deklarację elementu
  w restrykcji. Bez tego element w miejscu symbolu `strict` byłby niepoprawną restrykcją (ctG001,
  particlesHa020 i ok. 250 innych przypadków z oczekiwaniem z 1.0 i 1.1). Przy okazji poprawiony kontekst
  schematu dla schematów: w restrykcji `complexContent` element `openContent` wymaga cząstki (complex018).
  VER-030. Tryb 1.1: 41 569 / 41 661 (+31, −3). Trzy przypadki MS (elemZ026, particlesK006, particlesV020) mają
  oczekiwanie z reguł cząstek 1.0, a według 1.1 restrykcja jest poprawna (`docs/differences.md`). Tryb 1.0 bez
  zmian. Wszystkie 170 schematów MF kompiluje się w trybie 1.1 bez błędów, w czasie jak w 1.0 (2,26 s wobec
  2,32 s).
- **11.6, krok 1, zrobione 2026-12-17.** Fuzzery trybu 1.1 w samym rdzeniu, bez silnika XPath
  (`FuzzCompileV11`, `FuzzValidateV11` w `xsd/fuzz11_test.go`): dwa dokumenty schematu (s.xsd i o.xsd, żeby
  include, redefine i override miały cel), ziarna z przypadków W3C 1.1 z konstrukcjami 1.1 poza asercjami
  i alternatywami. Oprócz zwykłych niezmienników sprawdzają, że tryb 1.1 nigdy nie zgłasza
  `errors.ErrUnsupported`. Są w pakiecie `xsd`, więc kolejka stacji (`mkjob.sh`) buduje je bez zmian; fuzzery
  modułu `xsd11` wymagają osobnego `vendor/` i na razie nie biegną na stacjach. Kampania 24 h rdzenia na fuzzer
  na pgx2 od 2026-12-17 09:33.
- **11.6, krok 2, zrobione 2026-12-17.** ·locally declared type· (3.4.4.1) i punkt 5 Element Locally Valid
  (Complex Type) (3.4.4.2): w trybie 1.1 typ dziecka i atrybutu musi dać się podstawić za typ deklaracji o tej
  nazwie w typie rodzica (i w jego bazach). Ma to znaczenie dla dzieci i atrybutów z symboli wieloznacznych,
  które dostają deklarację globalną innego typu (wild061 i podobne). Mapy liczy kompilacja po sprawdzeniach typów
  (`internal/schema/localtype.go`), walidacja tylko je czyta. Kod `cvc-complex-type.5` (w 1.0 istnieją tylko 5.1
  i 5.2). VER-031. Tryb 1.1: 41 580 / 41 661 (+11: dziesięć przypadków Wild i s3_8_6v01), tryb 1.0 bez zmian.
- **11.6, krok 3, zrobione 2026-12-17.** Dwie reguły typów prostych 1.1. (1) Type Derivation OK (Simple) 2.2.4
  (3.16.6.3): przez członkostwo w unii wyprowadza się tylko wtedy, gdy unia i unie pośrednie nie mają faset.
  W 1.1 {member type definitions} nie jest spłaszczone, więc typ prosty w trybie 1.1 trzyma bezpośrednie
  składowe obok spłaszczonych (z których korzysta walidacja wartości) i znacznik faset unii. VER-032.
  (2) NOTATION bez wyliczenia jako typ elementów listy albo składowa unii użytej w deklaracji daje
  `enumeration-required-notation` (część 2, 3.3.19). VER-033. Tryb 1.1: 41 591 / 41 661 (+11: simple012–016,
  simple092–093, stZ073b), tryb 1.0 bez zmian.
- **11.6, krok 4, zrobione 2026-12-17.** Cztery poprawki znalezione w pozostałych przypadkach. (1) Unia z fasetami
  jako składowa innej unii nie jest spłaszczana w trybie 1.1, więc jej fasety obowiązują (s3_16_2ii02, ii04).
  (2) Lista o jednym elemencie jest w kluczach równa swojej wartości (część 2, 2.2.3; id022). VER-034.
  (3) Grupa podstawienia w 1.1 obejmuje deklaracje abstrakcyjne (3.3.6.2), więc konkurują w UPA i EDC
  (sg-abstract-upa, upa2, edc); element z deklaracją abstrakcyjną odrzuca teraz `cvc-elt.2` zamiast
  `cvc-complex-type.2.4`, a lista oczekiwanych elementów w komunikacie ich nie podaje. VER-035. (4) W obu trybach:
  wymagane użycie atrybutu `xsi:type` albo `xsi:noNamespaceSchemaLocation` spełnia sama obecność atrybutu
  (punkt 4 cvc-complex-type; complex009, complex010). Zrzut błędów 1.0 bez zmian, bo schemat 1.0 musi w tym celu
  importować przestrzeń xsi. VAL-008. Przypadek s3_4_2_4si03 (cykl grup atrybutów) zostaje jako różnica w
  `docs/differences.md`: 1.1 cykl dopuszcza. Tryb 1.1: 41 600 / 41 661 (+9).
- **11.6, krok 5, zrobione 2026-12-17.** (1) src-ct.5: `mixed` na `complexType` i `complexContent` zgodne
  (complex002). VER-036. (2) `##defined` w symbolu atrybutów nie obejmuje wbudowanych atrybutów `xml:` (wild054).
  VER-037. (3) Ograniczenia tożsamości w 1.1 pomijają węzły pominięte (3.11.4; wild101, wild103, wild104).
  VER-038. (4) EDC z symbolem wieloznacznym i deklaracją globalną: tabele typów równoważne (wild078, 079, 081).
  VER-039. Przy (4) wyszedł błąd kolejności: mapy komponentów globalnych (`Schema.Elements` i inne) wypełniały
  się dopiero po kontrolach końcowych, więc restrykcja według znaczenia z kroku 3 etapu 11.5 nie widziała
  deklaracji globalnych dla symboli `strict` i `lax` ani dla `##defined`. Teraz mapy są wypełniane przed
  kontrolami. Tryb 1.0 bez zmian (zrzut identyczny), bo w 1.0 kontrole końcowe tych map nie czytają. Tryb 1.1:
  41 612 / 41 661 (+12); grupa Wild przechodzi w całości.
- **11.6, krok 6, zrobione 2026-12-17.** src-redefine.6.2.2 w 1.1: redefinicja grupy bez odwołania do siebie
  przyjmuje podzbiór ciągów elementów oryginału (4.2.4), sprawdzany przeszukiwaniem par stanów z kroku 3 etapu
  11.5 bez porównania wiązań (tekst punktu wymaga tylko podzbioru ciągów); po limicie stanów reguły cząstek
  z 1.0 (schL5). VER-040. particlesZ033_g przeanalizowany: zestaw oczekuje błędu UPA z 1.0 (element `m1` przed
  `xs:any`), którego w 1.1 nie ma (3.8.6.4); wpis w `docs/differences.md`. Tryb 1.1: 41 613 / 41 661 (+1).
  Wszystkie przypadki, które przechodzą w 1.0, a nie przechodzą w 1.1, są teraz opisane albo czekają na
  goxpath3go v0.2.0 (cta0022).
- **11.6, kampania fuzzingu na `6d09d6c`, 2026-12-17.** Oba fuzzery 1.1 (pgx2, 9 procesów każdy) zatrzymały
  się na wejściu przekraczającym 10 s: cykl `override` → `include` z dzieckiem override bez nazwy. Dziecko bez
  nazwy nigdy nie było zastępowane (punkt 4 dodatku F.2 porównuje rodzaj i nazwę), więc każdy obieg cyklu
  dopisywał jego kopię, podpis zestawu się zmieniał i pamięć wczytanych dokumentów nie łapała powtórzenia;
  przy dwóch elementach override wzrost wykładniczy do limitu głębokości. Poprawka: dziecko identyczne
  (ten sam podpis) z dzieckiem O też jest zastąpione; kopia identyczna nie zmienia zbioru komponentów.
  Kampanię trzeba powtórzyć na kodzie końcowym (K5).
- **11.6, goxpath3go v0.2.0, 2026-12-18.** Moduł `xsd11` podbity do podpisanego tagu goxpath3go v0.2.0
  (sprawdzony `git tag -v`; pośrednio goregexgo v0.3.0) i ustawia `EvalOptions.EmptyDefaultCollection`: domyślna
  kolekcja jest pusta (3.13.4.1, pkt 9–10). cta0022 przechodzi. Tryb 1.1: 41 614 / 41 661 (+1). Pozostałe
  niezaliczone przypadki trybu 1.1 albo nie przechodzą też w 1.0, albo są opisane w `docs/differences.md`.
  `BenchmarkCost11` nie powtórzony: pomiary czasu wstrzymane przez właściciela.
- **11.6, dokumenty i pomiary, 2026-12-20.** Kampania `goxsdgo-f0b73bb` na pgx2: FuzzCompileV11 i
  FuzzValidateV11 po 24 h rdzenia, 2,48 mld wykonań, bez błędu (`docs/test-log.md`). KI-10 bez XSD 1.1, nowy
  KI-19 z ograniczeniami trybu 1.1. Pomiary: `BenchmarkValidateJPK` 371,9 ms wobec 373,2 ms na `1635feb`,
  `BenchmarkCost11` bez zmian po goxpath3go v0.2.0 (`docs/testing.md`).
- **11.6, porównanie z Xerces-J, 2026-12-20.** Xerces-J 2.12.2 (wariant XSD 1.1, suma SHA-512 z archiwum
  Apache) jako czarna skrzynka przez JAXP w Nashornie (`jjs`, Java 8 na pgx1; na Macu nic nie instalowano),
  narzędzie `tools/xerces11`, opis w `docs/methodology.md`. Na 41 661 przypadkach trybu 1.1: goxsdgo 41 614,
  Xerces-J 41 236, ten sam werdykt w 41 233; tylko Xerces-J przechodzi 20 przypadków, wszystkie ze znanych
  różnic (gMonth002/004, reJ* z Unicode 15, xv003/006/008 z regułami nazw XML 1.0 5e, s3_4_2_4si03); tylko
  goxsdgo 398 (najwięcej Particles, Wildcards, Override, DataTypes, Regex). Xerces-J przekroczył 60 s w 9
  przypadkach. Z dokumentów etapu 11.6 zostaje decyzja właściciela o wydaniu.
- **11.6, wydanie v0.8.0, 2026-12-21.** Właściciel zlecił wydanie. Kampania K5 na kandydacie `1ce471f`: sześć
  fuzzerów rdzenia i dwa fuzzery modułu `xsd11` (pierwszy raz na stacji; `fuzzboard submit` buduje już moduł
  zagnieżdżony), po 24 h rdzenia, bez błędu (M5 Pro i pgx1, `docs/fuzzing.md`). Moduł `xsd11` wymaga w `go.mod`
  rdzenia v0.8.0, a `replace ../` zostaje dla budowania w repozytorium (w programie użytkownika `replace` modułu
  zależnego nie działa). Tagi `v0.8.0` i `xsd11/v0.8.0` na tym samym commicie. `tools/evidence` uruchamia też testy
  modułu `xsd11`, bo bez nich wymagania VER z testami w tym module były w macierzy nieprzypisane.

## Plan etapów 11.3 i 11.4 (2026-12-15)

Podstawa: kod `8bd9e8a`, tryb 1.1 40 258 / 41 661, 1 403 przypadki niezaliczone. Podział według pierwszej
konstrukcji zgłoszonej jako `unsupported-xsd11`. Schemat z konstrukcją XPath gdziekolwiek liczy się do 11.4,
a z `xs:override` albo `vc:` do 11.5:

- 11.3: 532;
- 11.4: 513;
- 11.5: 124;
- 240 bez nieobsługiwanej konstrukcji, czyli reguły zmienione w 1.1. Z nich ok. 90 to `xs:all` (11.3), ok. 25
  `ref` w ograniczeniach tożsamości (11.3), ok. 10 kilka głów grupy podstawienia (11.3) i ok. 20 restrykcja cząstek
  (11.5). 19 przypadków MS-Regex nie przechodzi także w 1.0 (zapadka 1.0), a XmlVersions i XML11Support dotyczą
  XML 1.1, którego nie obsługujemy.

### 11.3: bez XPath, kroki w kolejności zysku

Każdy krok to osobna zmiana. Do każdej należą:
- wymagania VER-015 i dalsze z testem 1.0 wobec 1.1;
- nowe kody w `xsd/codes.go`, `xsd/compat.go` i `catalog.json` modułu komunikatów;
- zapadka 1.1 w górę, a 1.0 i zrzut `TestDumpErrors` bez zmian;
- pomiar `BenchmarkValidateJPK` na przemian z HEAD.

1. **`notQName` i `notNamespace`** (część 1, 3.10): `##defined`, `##definedSibling`, nazwy wykluczone
   w składniku wieloznacznika, nowe reguły sumy i przecięcia (`cos-aw-union`, `cos-aw-intersect`) oraz podzbioru
   (`cos-ns-subset`), także dla wieloznaczników atrybutów. Ok. 270 przypadków.
2. **`xs:all` w 1.1** (3.8): `maxOccurs` cząstek większe od 1, wieloznaczniki w `xs:all`, `xs:group` do grupy
   `all`, rozszerzenie `all` przez `all`. Dopasowanie liczy wystąpienia każdej cząstki osobno, w czasie liniowym
   jak dziś (`TestPathological` dostaje przypadek `all` z dużymi licznościami). Ok. 90 przypadków + część z kroku 3.
3. **`xs:openContent` i `xs:defaultOpenContent`** (3.4.2.3): tryby `interleave` i `suffix`, `appliesToEmpty`,
   `mode="none"`, dziedziczenie przy rozszerzeniu i ograniczeniu. Ok. 180 przypadków.
4. **`defaultAttributes` i `defaultAttributesApply`** (3.4.2): grupa atrybutów doklejana do typów złożonych.
   Ok. 55 przypadków.
5. **Lokalny `targetNamespace`** na elemencie i atrybucie (3.3.2, 3.2.2, tylko wewnątrz ograniczenia typu
   złożonego). Ok. 36 przypadków.
6. **Atrybuty `inheritable`** (3.2): składnia, właściwość składnika i zgodność przy ograniczeniu. Samo
   dziedziczenie jest widoczne tylko w alternatywach typów, więc przypadki z `xs:alternative` przechodzą
   dopiero w 11.4, a drzewo atrybutów dziedziczonych buduje walidator już tutaj. Ok. 56 przypadków, część w 11.4.
7. **`ref` na `xs:key`, `xs:unique`, `xs:keyref`** (3.11.2) i **lista głów `substitutionGroup`** (3.3.2,
   3.3.6). Ok. 35 przypadków.

Szacunek: 20–30 h, ok. +600 przypadków (część zależy od 11.4). Otwarte rozstrzygnięcia wpisujemy w trakcie do
„Stanu etapów”.

### 11.4: interfejs XPath i moduł `xsd11`

Warunki startu:
- podpisany tag goxpath3go v0.1.0: **spełniony**, tag na `255b986` z 2026-12-16 (raport sesji XPATH3: podpis ED25519,
  CI 6/6, fuzzing wydania 24 h rdzenia na FuzzEvaluate i FuzzCompile). API bez zmian względem próby na `1defa11`
  (między nimi tylko komentarze). Domyślne limity goxpath3go to 20 000 000 kroków, 1 000 000 elementów sekwencji
  i 16 MiB; wartości 1 000 000 / 10 000 / 1 MiB z pkt 4 decyzji to zalecenie dla asercji, które ustawiamy sami
  przez `EvalOptions`. `BuildOptions.ElementRoot`: `StartElement` dostaje wszystkie przestrzenie nazw w zasięgu,
  a element korzenia asercji zostaje bez typu;
- goxsdgo w rdzeniu na goxmlgo v0.6.0, bo tej wersji wymaga goxpath3go. Podbicie to osobny commit według
  procedury z `CLAUDE.md`: `TestDumpErrors` przed i po, zapadki, pomiar szybkości, `CHANGELOG.md` i wymagania
  delegowane: **spełniony** 2026-12-16, wyniki bez zmian (`docs/results/goxmlgo-v0.6.0/`).

Kroki:

1. **Interfejs w rdzeniu** (`xsd.XPathEngine` i `Config.XPath`):
   - kompilacja wyrażenia z kontekstem statycznym XSD: przestrzenie nazw, `xpathDefaultNamespace`, język
     (podzbiór CTA albo pełny XPath 2.0);
   - budowa drzewa elementu z typami i wartościami typowanymi;
   - ocena do wartości logicznej z limitami;
   - rozróżnienie błędu statycznego, błędu dynamicznego i przekroczenia limitu.
   Bez silnika schemat z `xs:assert`, `xs:assertion` albo `xs:alternative` kończy się kodem `xsd11-xpath-engine`.
2. **Schemat**:
   - `xs:assert` (także dziedziczone z typu bazowego), faseta `assertion` i `xs:alternative` z tabelą typów;
   - `xs:error` jako typ i usunięcie go z `unsupported11Types`;
   - `xpathDefaultNamespace` na `xs:schema`, `xs:assert`, `xs:alternative` i w ograniczeniach tożsamości;
   - „Element Declarations Consistent” z tabelami typów.
3. **Walidacja**:
   - alternatywa wybiera typ przed `xsi:type` na drzewie elementu i jego atrybutów, z atrybutami dziedziczonymi
     z kroku 6 etapu 11.3;
   - poddrzewo elementu z asercjami jest buforowane z limitem: nowe pola `DocumentLimits` na liczbę węzłów
     i bajty, przekroczenie daje `ErrLimit`;
   - faseta `assertion` dla wartości prostych;
   - kody `cvc-assertion`, `cvc-type-alternative`, `cvc-assertions-valid` i reguły `xs:error`.
4. **Moduł `xsd11/`** z własnym `go.mod`:
   - implementacja interfejsu na goxpath3go;
   - `replace` na rdzeń tylko w CI i testach lokalnych;
   - w CI `go list -m all` osobno dla obu modułów oraz test rozmiaru: program na samym rdzeniu nie zawiera
     pakietów goxpath3go, a jego rozmiar trafia do `docs/testing.md`.
5. **Testy**:
   - `TestW3CSuite11` z silnikiem musi być w module `xsd11`: test rdzenia nie może go importować, bo `go.mod`
     rdzenia wymagałby wtedy goxpath3go (ADR 0014);
   - test rdzenia zostaje bez silnika i liczy przypadki z XPath jako nieobsługiwane;
   - zapadka 1.1 jest jedna, zapisywana przez test modułu `xsd11`;
   - ziarna `FuzzCompile` i `FuzzValidate` z asercjami i alternatywami w module `xsd11`;
   - powtórzenie pomiaru kosztu z sekcji „Pomiar 2026-12-15” tym samym dokumentem syntetycznym.

Szacunek: 25–35 h, ok. +470 przypadków (próba dała +361 na bazie `bb91169`; reszta dochodzi z etapu 11.3).

## Konsekwencje

- Kod biblioteki rośnie znacząco (szacunek: 3–5 tys. wierszy bez XPath, który zostaje w goxpath3go).
- Użytkownik bez XSD 1.1 nie dostaje goxpath3go ani w `go.mod`, ani w binarce; użytkownik XSD 1.1 dodaje
  zależność od modułu `xsd11` i przekazuje silnik w `Config`.
- Dwa moduły w jednym repozytorium: osobne tagi, osobne `go.sum`, CI dla obu, `replace` w testach.
- Każdy etap zmienia kod biblioteki, więc licznik K5 zeruje się przy każdym wydaniu z 1.1.
- Podbicie goxmlgo do v0.6.0 w rdzeniu: moduł `xsd11` wymaga go przez goxpath3go, a wybór minimalnej wersji
  w programie użytkownika i tak da rdzeniowi v0.6.0, więc rdzeń ma być na nim testowany. Idzie procedurą z CLAUDE.md: wpis w `CHANGELOG.md`,
  `TestDumpErrors` przed i po, K1–K3, szybkość, wersje w wymaganiach delegowanych.
- README zmienia wiersz „XSD 1.1” w tabeli porównania dopiero po etapie 11.6 i z odsyłaczem do zapadki 1.1.
- Odbiorcy walidujący pliki MF nic nie zmieniają: domyślny tryb to 1.0.

## Pytania do właściciela (rozstrzygnięte 2026-12-15)

1. ~~Czy XSD 1.1 wchodzi do zakresu goxsdgo (zmiana ADR 0001 i KI-10)?~~ Rozstrzygnięte 2026-12-15: tak, XSD 1.0
   domyślnie, XSD 1.1 opcjonalnie (`Config.Version`). Obsługę 1.1 ogłaszamy (README, KI-10) dopiero po etapie
   11.6; wcześniej najwyżej jako częściową, z liczbą przypadków W3C i odsyłaczem do pomiaru.
2. ~~Czy zależność od goxpath3go (i pośrednio od goregexgo w liście modułów) jest akceptowalna (zmiana ADR
   0014)?~~ Tak, ale tylko w osobnym module `xsd11`; rdzeń zostaje przy goxmlgo (decyzja pkt 3).
3. ~~Czy pełny XPath 2.0 w alternatywach (`full-xpath-in-CTA`), czy tylko wymagany podzbiór?~~ Pełny XPath 2.0;
   zapadka 1.1 liczy oczekiwania z żetonem `full-xpath-in-CTA`, nie `restricted-xpath-in-CTA`.
4. ~~Czy porównanie zewnętrzne ma używać Xerces-J (wolny), czy także Saxon-EE (licencja)?~~ Tylko Xerces-J.
5. ~~Kolejność etapów: czy zaczynamy od 11.1–11.3 (bez XPath) przed tagiem goxpath3go?~~ Właściciel zostawił
   wybór sesji: zaczynamy od 11.1–11.3 i 11.5, które nie potrzebują XPath; 11.4 po tagu goxpath3go v0.1.0.
