# Plan

Szacunki z 2026-11-24, w godzinach pracy z asystentem. Kryteria zakończenia całości: ADR 0001, kryteria K1–K9.

| Etap | Zakres | Szacunek | Stan |
|---|---|---|---|
| 0 | infrastruktura testów: pobranie i przypięcie zestawu W3C (pytanie 1), czytnik metadanych zestawu (`*.testSet`, oczekiwane werdykty), raport zaliczeń według grup (Microsoft, Sun, NIST, Boeing, IBM), test pokrycia wymagań, szkielet fuzzingu, `tools/compare` z `goxsdval` (`-tags libxml2`), korpus MF z plikiem oczekiwań | 6–10 h | zrobione 2026-11-25: `tools/fetch` (Go i Python, ADR 0003), `internal/w3c`, `TestW3CSuite`, `TestSchemaCorpus`, `TestInstanceCorpus`, `TestRequirementsCovered`, `FuzzCompile`, `FuzzValidate`, zapadki, `tools/compare` (libxml2: W3C 98,5%, MF 170/170 i 8/8) |
| 1 | czytnik XML: XML 1.0 Fifth Edition i przestrzenie nazw, strumieniowo, wiersz i kolumna, dobra forma, DOCTYPE bez rozwijania encji zewnętrznych, limity (pytanie 3) | 12–18 h | zrobione 2026-11-25: `internal/xmlreader` (ADR 0004), XML Conformance 1725/1727, XML-001…017, `FuzzReader`, ok. 195 MB/s; do podłączenia w etapach 3 i 5 |
| 2 | typy proste: 44 typy wbudowane, przestrzeń wartości i leksykalna, normalizacja białych znaków, wszystkie aspekty (`length`, `pattern`, `enumeration`, `totalDigits`, `fractionDigits`, zakresy…), listy i unie, tłumacz wyrażeń regularnych XSD → RE2 | 20–30 h | zrobione 2026-11-25: `internal/datatypes`, `internal/regex` (ADR 0005), DT-001…018, RE-001…011; pomiar pośredni NIST 22 678 / 22 678 odczytanych, MS-Regex 2 772 / 2 789; K1 dla typów po etapie 3 |
| 3 | wczytanie schematu: komponenty z dokumentu schematu, `include`, `import`, `redefine`, rozwiązywanie nazw i przestrzeni, `fs.FS` bez sieci, katalog przestrzeń → plik, ograniczenia poprawności schematu (rozdział 3 części 1) z kodami błędów | 20–30 h | zrobione 2026-11-25: `internal/schema` (ADR 0006), testy schematów W3C 14 048 / 14 393, schematy MF 170 / 170, SCH-001…020; UPA, EDC i restrykcja cząstek w etapie 4 |
| 4 | typy złożone i modele zawartości: rozszerzenie i ograniczenie (z kontrolą poprawnego ograniczenia), `sequence`/`choice`/`all`, liczności jako liczniki, UPA, EDC, symbole wieloznaczne, grupy podstawienia, `abstract`, `block`, `final`, `mixed`, `nillable` | 20–30 h | zrobione 2026-11-25: `internal/schema` (`model.go`, `restrict.go`, `subst.go`), ADR 0007, testy schematów W3C 14 370 / 14 384, MF 170 / 170, CM-001…015, `TestPathological`, `FuzzContentModel` |
| 5 | walidacja dokumentu: strumieniowa ocena elementów i atrybutów, `xsi:type`, `xsi:nil`, wartości domyślne i stałe, ograniczenia tożsamości z podzbiorem XPath, zbieranie błędów z limitem, ścieżka elementu | 15–20 h | zrobione 2026-11-25: `internal/validate` (ADR 0008), W3C 39 367 / 39 439 (testy dokumentów 24 997 / 25 055), korpus MF i syntetyczny 15 / 15, VAL-001…022; K6: 1 GB w 5,8 MB; K7: 1,30× libxml2 |
| 6 | błędy dla ludzi i zgodność z odbiorcą: katalog kodów, parametry błędów, tabela `compat` do kodów libxml2, pierwszy błąd w tym samym miejscu co libxml2, `differences.md`, opcjonalna funkcja zwrotna z wartością typowaną (pytanie 6) | 8–12 h | zrobione 2026-11-25: katalog 234 kodów (`xsd/codes.go`, `docs/errors.md`), compat 223 / 223 (189 zaobserwowanych, 34 przypisanych), `docs/differences-libxml2.md` (528 rozbieżności, wszystkie skategoryzowane), `Config.OnValue`, ERR-001…008, ADR 0009 |
| 6b | szczegóły błędu dla odbiorcy (`Reason`, `Namespace`, `Type`, miejsce wstawienia) | — | zrobione 2026-11-25: ADR 0010, ERR-009…012, `docs/migrating-from-libxml2.md`; komunikaty dla ludzi wydzielone 2026-11-26 do osobnego modułu (ADR 0010, punkt 2) |
| 7 | utwardzanie: przypadki patologiczne, fuzzing, pamięć przy pliku 1 GB, testy wydajności na dużych JPK | 8–12 h | zrobione 2026-11-25 poza K5: `51b65ae` i `d8c4e60`, ADR 0011; `TestPathological` (14 przypadków liniowych, 6 ponad limitem), K6 1 GB w 6,3 MB, K7 1,05× (syntetyk) i 1,19× (korpus prywatny), DET-001…006, SAFE-001…003, `tools/fuzz`; K5 spełnione 2026-12-07 na `0ea74f9` (sześć fuzzerów po 24 h rdzenia, M5 Pro, z instrumentacją) i 2026-12-15 na `6eccbbd` (v0.7.1, pgx1); wcześniejsze kampanie na Synology biegły bez instrumentacji i się nie liczą, kampanie z instrumentacją znalazły KI-14, KI-15 i KI-16 (`docs/fuzzing.md`) |
| 8 | odbiór: pomiar K1–K9, pakiet dowodów, próba przepięcia u odbiorcy na jego testach | 4–6 h | w toku: pakiet dowodów `tools/evidence` (`629aad0`, `docs/evidence.md`, `docs/measurements.json`, EVD-001…005); K8 spełnione na gałęzi xml.pro `feat/goxsdgo-engine` (`4c07f5b5`: testy odbiorcy przechodzą w obu silnikach, ten sam werdykt dla 16 dokumentów publicznych i 172 plików klientów, wydajność 1,03–1,09× gomfxml); K5 spełnione 2026-12-07; 2026-11-25: opcja `Config.NameRules` (ADR 0012), grupa Missing bez zmian (zestaw oczekuje sprzecznych werdyktów) |
| | **razem** | **115–170 h** | |

## XSD 1.1 (tryb opcjonalny, ADR 0016)

| Etap | Zakres | Stan |
|---|---|---|
| 11.1 | `Config.Version`, osobna zapadka 1.1, reguły zmienione w 1.1 | zrobione 2026-12-15 (`b4d9b00`): 39 974 / 41 661, tryb 1.0 bez zmian; VER-001…012 |
| 11.2 | typy i fasety 1.1 (`dateTimeStamp`, `dayTimeDuration`, `yearMonthDuration`, `anyAtomicType`, `explicitTimezone`, rok 0000, `anyURI`) | zrobione 2026-12-15 (`4086b1f`, poprawka po CI): 40 258 / 41 661, tryb 1.0 bez zmian; VER-013, VER-014 |
| 11.3 | `notQName`/`notNamespace`, `openContent`, `defaultAttributes`, `xs:all` 1.1, lokalny `targetNamespace`, atrybuty dziedziczone, `ref` w ograniczeniach tożsamości, wiele głów `substitutionGroup` | zrobione 2026-12-16 w siedmiu krokach: 40 905 / 41 661 (z 40 258); VER-015…022. Zbiór atrybutów dziedziczonych liczy 11.4 |
| 11.4 | interfejs XPath, moduł `xsd11` na goxpath3go; asercje, alternatywy, `xs:error` | w toku: krok 1 (interfejs `xsd/xpath`, moduł `xsd11`, `xs:assert`), krok 2 (faseta `assertion`) i krok 3 (alternatywy, `xs:error`) i krok 4 (fuzzery 1.1, pomiar kosztu) 2026-12-16, 41 375 / 41 661; krok 5 (`fn:base-uri`) 41 376 / 41 661; zostaje `cta0022` (pusta domyślna kolekcja, czeka na opcję goxpath3go) |
| 11.5 | `xs:override`, `vc:`, semantyczna restrykcja typu złożonego | zrobione 2026-12-17: krok 1 (`vc:`) 41 446, krok 2 (`xs:override`) 41 541, krok 3 (restrykcja według znaczenia) 41 569 / 41 661 |
| 11.6 | wydanie z 1.1: fuzzing, porównanie z Xerces-J, dokumenty | w toku: krok 1 (fuzzery 1.1 w rdzeniu, kampania na pgx2) krok 2 (·locally declared type·) krok 3 (unie i NOTATION w 1.1) krok 4 (unie zagnieżdżone, klucze, grupy podstawienia, atrybuty xsi) krok 5 (src-ct.5, `##defined`, tożsamość przy `skip`, EDC z symbolem) krok 6 (src-redefine.6.2.2 na językach) 2026-12-17, goxpath3go v0.2.0 (pusta kolekcja domyślna) 2026-12-18, 41 614 / 41 661 |

Walidator odniesienia w `tools/compare`: `goxsdval` z libxml2 2.15.3 lub nowszą (wersja przypięta w pomiarach).

Rozmiar docelowy: 10–14 tys. linii kodu bez testów (dla porównania: moduł schematów libxml2 w C ma ok. 29 tys. linii,
same walidacje bez parsera XML).

Kolejność jest zależnością: etap 3 potrzebuje czytnika z etapu 1 i typów z etapu 2; etap 5 potrzebuje 3 i 4. Etapy 1 i 2
można prowadzić równolegle. Liczba zaliczonych przypadków W3C, w podziale na grupy, jest datowaną miarą postępu po każdym
etapie; pierwsze liczby (typy proste z grupy NIST) pojawią się po etapie 2.
