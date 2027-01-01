# Dziennik fuzzingu

Kryterium K5 (ADR 0001): fuzzery bez paniki i bez naruszenia niezmienników przez co najmniej 24 h łącznie na
kandydacie do wydania. Kampanię prowadzi `tools/fuzz` (ADR 0011); każdy przebieg dopisuje tu jeden wiersz.

**Decyzja właściciela z 2026-11-25:** fuzzing nie działa lokalnie w dzień, bo zajmuje procesory i przekłamuje czasy
innych sesji. Kampania działa na serwerze Synology z paczki bez narzędzi Go (niżej). Lokalnie najwyżej w nocy:

```sh
go -C tools/fuzz run . -root ../.. -duration 24h            # pełna kampania: 7 fuzzerów po ok. 3,4 h
go -C tools/fuzz run . -root ../.. -duration 21h -rounds 3  # to samo w trzech rundach (np. noce)
go -C tools/fuzz run . -root ../.. -only Validate -duration 1h
```

## Kampania na serwerze bez Go (Synology)

Paczkę buduje się na komputerze z Go, z czystego commitu kandydata:

```sh
go -C tools/fuzz run . -root ../.. -pack ../../out/fuzzpack   # out/fuzzpack/ i out/fuzzpack.tar.gz (ok. 42 MB)
go -C tools/fuzz run . -root ../.. -pack ../../out/fuzzpack -targets linux/amd64   # tylko jedna architektura
go -C tools/fuzz run . -root ../.. -pack ../../out/fuzzpack -data=false            # bez danych testowych
```

Paczka zawiera binarki testów fuzzerów z `go test -c -fuzz=Fuzz` (z instrumentacją pokrycia, `CGO_ENABLED=0`,
statyczne) dla linux/amd64 i linux/arm64,
wejścia regresji `testdata/fuzz/*` pakietów oraz pobrane dane testowe, które fuzzery czytają jako wejścia startowe
(schematy i przykłady MF, zestaw W3C XSD, XML Conformance), w tym samym układzie katalogów co repozytorium. Danych
prywatnych w niej nie ma. Na serwerze (sh, BusyBox ash albo dash; bez bash):

```sh
tar -xzf fuzzpack.tar.gz && cd fuzzpack
WORK=/volume1/fuzz/work ./run.sh 1425 3   # 1425 min (23 h 45 min) łącznie, 3 workery; domyślnie: CPU - 1
```

`run.sh` uruchamia kolejno każdy fuzzer (`-test.fuzz`, `-test.fuzztime`, `-test.parallel`, `-test.fuzzcachedir`,
`-test.timeout 0`) w katalogu `tree/<pakiet>`, z równym podziałem czasu; dziennik `$WORK/journal.tsv` (data, commit,
pakiet, fuzzer, sekundy, wykonania, wynik), pełne wyjście w `$WORK/logs/`, korpus fuzzerów rośnie w `$WORK/cache/`
między uruchomieniami. Kończy się podsumowaniem i kodem wyjścia 1, gdy któryś fuzzer zawiódł; znalezione wejście
leży wtedy w `tree/<pakiet>/testdata/fuzz/<Fuzzer>/` i trzeba je przenieść do repozytorium jako test regresji.
Wiersze dziennika z serwera dopisuje tutaj:

```sh
go -C tools/fuzz run . -root ../.. -import /ścieżka/do/journal.tsv   # wynik z dopiskiem „(Synology)”
```

## Jak liczymy godziny do K5

- Liczy się czas przebiegów zakończonych wynikiem „ok” na jednym commicie kandydata albo na commitach późniejszych,
  które nie zmieniają kodu biblioteki poza testami (sprawdza to `git diff --stat <kandydat> -- . ':!*_test.go'
  ':!*testdata/*' ':!docs' ':!*.md' ':!tools' ':!.github' ':!.claude'` — pusty wynik; od 2026-11-26 także dane
  testowe w każdym katalogu `testdata`, pliki `.md`, CI i ustawienia Claude).
- Wiersz z oznaczeniem „(zmiany)” to przebieg na kodzie z niezatwierdzonymi zmianami: nie liczy się do K5.
- Wiersz z oznaczeniem „bez instrumentacji” to przebieg binarki zbudowanej bez `-fuzz` (wszystkie paczki
  `tools/fuzz -pack` do 2026-11-30, więc wszystkie przebiegi na Synology do tego dnia): fuzzer mutował ziarna na
  ślepo, nie śledząc pokrycia, więc przebieg nie liczy się do K5 (`tools/evidence` pomija go). Od 2026-12-04 paczka
  buduje binarki z `-fuzz=Fuzz`; początek dziennika fuzzera ma pokazywać `gathering baseline coverage`.
- Przebieg zakończony błędem zeruje licznik dla kodu, którego dotyczy: błąd naprawiamy, wejście zostaje w
  `testdata/fuzz/<Fuzzer>/` jako test regresji, a godziny liczymy od nowego commitu.
- Od v0.5.0 (ADR 0014) kod czytnika jest w module goxmlgo; jego wersja w `go.mod` jest częścią kodu biblioteki, więc
  podbicie goxmlgo zeruje licznik tak samo jak zmiana kodu goxsdgo.
- Since 2027-01-01 the nested module `xsd11` (its own `go.mod`, it imports the core and the core does not import it)
  is library code only for its own fuzzers (`FuzzCompile11`, `FuzzValidate11`): a change in `xsd11`, including its
  goxpath3go version, resets their count but not that of the fuzzers of the core, which cannot reach it. A change in
  the core resets every fuzzer, those of `xsd11` too. `.gitignore` is not library code. `tools/evidence` applies
  this per row (`libraryPathspec`).
- Wejścia startowe pochodzą z pobranych danych testowych (schematy i przykłady MF, próbka zestawu W3C; do v0.4.1
  także XML Conformance dla `FuzzReader`); bez nich fuzzery startują z wejść wpisanych w kod. Danych prywatnych nie używamy.

## Fuzzery

| Fuzzer | Pakiet | Niezmienniki |
|---|---|---|
| `FuzzReader` | do v0.4.1 `xmlreader` (do 2026-11-26 `internal/xmlreader`); od v0.5.0 w goxmlgo (`docs/fuzzing.md` tamże) | brak paniki; czytanie się kończy; pozycje tokenów i błędów w granicach wejścia; błąd zawsze typu `*Error` |
| `FuzzRegexTranslate` | `internal/regex` | brak paniki; wynik tłumaczenia kompiluje się w RE2 albo daje `regex-too-large`; czas tłumaczenia ograniczony |
| `FuzzLexical` | `internal/datatypes` | postać kanoniczna należy do przestrzeni leksykalnej, oznacza tę samą wartość i jest stała |
| `FuzzDecimal` | `internal/datatypes` | `Decimal` zgodny z niezależnym wzorcem na `big.Rat`: przyjęcie literału, porządek, znak, postać kanoniczna, liczba cyfr, jednoznaczna reprezentacja |
| `FuzzContentModel` | `internal/schema` | automat z licznikami daje te same wyniki co niezależne dopasowanie wzorcowe |
| `FuzzCompile` | `xsd` | brak paniki; powtarzalność; każdy błąd schematu z kodem i pozycją w granicach dokumentu; czas ograniczony |
| `FuzzValidate` | `xsd` | brak paniki; powtarzalność; każdy błąd z kodem, komunikatem i pozycją w granicach dokumentu; czas ograniczony |

## Przebiegi

| Data | Commit | Pakiet | Fuzzer | Czas | Wykonania | Wynik |
|---|---|---|---|---|---|---|
| 2026-11-25 15:59 | `51b65ae` | ./internal/datatypes | `FuzzDecimal` | 15m3s | 107809772 | ok; przebieg przerwany po 15 min (decyzja właściciela), kampania przeniesiona na Synology |
| 2026-11-25 15:59 | `51b65ae` | ./internal/datatypes | `FuzzLexical` | — | — | nieuruchomiony (kampania przerwana) |
| 2026-11-25 15:59 | `51b65ae` | ./internal/regex | `FuzzRegexTranslate` | — | — | nieuruchomiony (kampania przerwana) |
| 2026-11-25 15:59 | `51b65ae` | ./internal/schema | `FuzzContentModel` | — | — | nieuruchomiony (kampania przerwana) |
| 2026-11-25 15:59 | `51b65ae` | ./internal/xmlreader | `FuzzReader` | — | — | nieuruchomiony (kampania przerwana) |
| 2026-11-25 15:59 | `51b65ae` | ./xsd | `FuzzCompile` | — | — | nieuruchomiony (kampania przerwana) |
| 2026-11-25 15:59 | `51b65ae` | ./xsd | `FuzzValidate` | — | — | nieuruchomiony (kampania przerwana) |

Stan K5 (2026-11-25): na kandydacie `51b65ae` zaliczone 15 min (`FuzzDecimal`, bez błędów); do 24 h brakuje
23 h 45 min. Wcześniejsze przebiegi z etapów 1–5 (łącznie ok. 30 min, na innych commitach, poza dziennikiem) i 90 s `FuzzDecimal` na kodzie
przed commitem nie liczą się do K5.

## Zlecenie na Synology (2026-11-25)

Paczka z `d8c4e60` (kod biblioteki jak w kandydacie `51b65ae`) wgrana do `~/fuzz/goxsdgo/7aa29c4/` na Synology (katalog nazwany pierwotnym identyfikatorem)
„StormSyn” (DS224+, x86_64, 4 rdzenie Celeron J4125) i ustawiona 2026-11-25 16:22 we wspólnej kolejce `~/fuzz/queue.sh`:
1425 min (23 h 45 min brakujące do K5), 3 workery, `nice -n 19`. Ziarna wszystkich 7 fuzzerów przechodzą na serwerze.
Kampania ruszy po zakończeniu trwającego fuzzingu `gomdgo`. Po zakończeniu: skopiować
`~/fuzz/goxsdgo/7aa29c4/fuzzpack/work/journal.tsv` i dopisać `go -C tools/fuzz run . -root ../.. -import journal.tsv`;
wejścia łamiące niezmiennik leżą w `fuzzpack/tree/<pakiet>/testdata/fuzz/`.

## Identyfikatory po przepisaniu historii (2026-11-25)

Tego dnia przepisano opisy wszystkich commitów (jedna linia `Made with the help of Claude Code`), więc ich
identyfikatory się zmieniły; zawartość plików bez zmian. Kandydat K5 `2e813e9` to teraz `59d6910`, a paczka
`7aa29c4` to teraz `4106d3f`. Paczka na Synology ma wpisane stare identyfikatory (katalog `~/fuzz/goxsdgo/7aa29c4/`,
kolumna commit w `journal.tsv`): przed `-import` zamień w dzienniku `7aa29c4` na `4106d3f`
(`sed -i '' 's/\t7aa29c4\t/\t4106d3f\t/' journal.tsv`), żeby pakiet dowodów zaliczył godziny do kandydata.
Stara historia: kopia lustrzana `../goxsdgo-backup-2026-11-25.git`.

## Identyfikatory po przepisaniu historii (2026-11-26)

Tego dnia z historii usunięto pakiet `messages` (wydzielony do osobnego modułu, ADR 0010), więc identyfikatory
commitów od etapu 6b znów się zmieniły; kod pakietów objętych fuzzingiem bez zmian. Kandydat K5 `59d6910` to teraz
`51b65ae`, paczka `4106d3f` to teraz `d8c4e60`. Przed `-import` zamień w dzienniku z Synology `7aa29c4` (albo
`4106d3f`) na `d8c4e60`: `sed -i '' 's/\t7aa29c4\t/\td8c4e60\t/; s/\t4106d3f\t/\td8c4e60\t/' journal.tsv`.
Pełne przypisanie starych identyfikatorów do nowych: `git log` w kopii `goxsdgo-backup-2026-11-26.git` obok
repozytorium (te same opisy commitów, w tej samej kolejności).

## Wynik kampanii na Synology (2026-11-25 19:57 – 2026-11-26 13:04)

Paczka z `d8c4e60` (kod biblioteki jak w `51b65ae`), 7 fuzzerów po 203 min, 3 workery, Synology „StormSyn”
(Celeron J4125). Dziennik zaimportowany 2026-11-26 (`-import`, identyfikator paczki `7aa29c4` zamieniony na `d8c4e60`).

| Data | Commit | Pakiet | Fuzzer | Czas | Wykonania | Wynik |
|---|---|---|---|---|---|---|
| 2026-11-25 19:57 | `d8c4e60` | ./internal/datatypes | `FuzzDecimal` | 3h23m0s | 1256022899 | ok (Synology, bez instrumentacji) |
| 2026-11-25 23:20 | `d8c4e60` | ./internal/datatypes | `FuzzLexical` | 1s | 0 | **błąd**: FAIL rc=1 input=internal/datatypes/testdata/fuzz/FuzzLexical/f16e7cb754284fef log=~/fuzz/goxsdgo/7aa29c4/fuzzpack/work/logs/20261125-232016-FuzzLexical.log (Synology, bez instrumentacji) |
| 2026-11-25 23:20 | `d8c4e60` | ./internal/regex | `FuzzRegexTranslate` | 11m50s | 47289214 | **błąd**: FAIL rc=1 input=internal/regex/testdata/fuzz/FuzzRegexTranslate/91dd650195e5d5ae log=~/fuzz/goxsdgo/7aa29c4/fuzzpack/work/logs/20261125-232017-FuzzRegexTranslate.log (Synology, bez instrumentacji) |
| 2026-11-25 23:32 | `d8c4e60` | ./internal/schema | `FuzzContentModel` | 3h23m0s | 918296274 | ok (Synology, bez instrumentacji) |
| 2026-11-26 02:55 | `d8c4e60` | ./internal/xmlreader | `FuzzReader` | 3h23m0s | 358040267 | ok (Synology, bez instrumentacji) |
| 2026-11-26 06:18 | `d8c4e60` | ./xsd | `FuzzCompile` | 3h23m1s | 136133422 | ok (Synology, bez instrumentacji) |
| 2026-11-26 09:41 | `d8c4e60` | ./xsd | `FuzzValidate` | 3h23m1s | 176876533 | ok (Synology, bez instrumentacji) |

Łącznie 17,1 h bez paniki; dwa przebiegi zakończone naruszeniem niezmiennika testu, żadne nie jest błędem biblioteki
(wejścia są w repozytorium jako regresje, w `internal/datatypes/testdata/fuzz/FuzzLexical/` i
`internal/regex/testdata/fuzz/FuzzRegexTranslate/`):

- `FuzzLexical`, `time` `20:00:00-07:00`: postać kanoniczna `03:00:00Z` (3.2.8.2: UTC, bez dnia) nie jest tą samą
  wartością według porządku z datą odniesienia (3.2.8, 3.2.7.4); różnica dokładnie jednej doby. Niespójność samej
  rekomendacji XSD 1.0 2e, biblioteka stosuje oba przepisy dosłownie; niezmiennik testu dopuszcza ten przypadek
  (`timeAcrossMidnight`), opis w `docs/known-issues.md` (KI-12).
- `FuzzRegexTranslate`, `(ab){0,999990}`: tłumaczenie i kompilacja RE2 2,2 s przy progu 2 s. Czas liniowy względem
  rozmiaru rozwinięcia (0,4 s na Apple M4); próg był za ciasny na wolny sprzęt (na Synology z `nice -n 19` obok innej kampanii 6,5–8,4 s). Próg 60 s.

Godziny nie liczą się do K5 dla v0.4.0: od `d8c4e60` zmienił się kod biblioteki (`xmlreader.Attr.Type`,
`Config.Resolve`). Nowa kampania na `v0.4.0` (z poprawionymi niezmiennikami, kod biblioteki bez zmian): niżej.

## Zlecenie na Synology (2026-11-26): kandydat v0.4.1

Paczka z `e715fa1` (kod v0.4.0), ustawiona w kolejce 2026-11-26 21:37, została wycofana przed startem
(23:36): poprawka KI-13 zmieniła kod biblioteki, więc jej godziny nie liczyłyby się dla wydania z poprawką.
Zamiast niej paczka z tagu `v0.4.1` (`985c49f`, kod biblioteki jak w `140b2de`) w `~/fuzz/goxsdgo/985c49f/`,
ustawiona 2026-11-26 23:37: 1440 min (24 h, 7 fuzzerów po ok. 205 min), 3 workery, `nice -n 19`, z nowym
niezmiennikiem `FuzzReader` (niżej). Ziarna wszystkich 7 fuzzerów przechodzą na serwerze. Wycofana przed startem
2026-11-27 (niżej).

## Nowy niezmiennik FuzzReader (2026-11-26)

`FuzzReader` sprawdza też, że strumień tokenów i błędów nie zależy od podziału wejścia na odczyty (jeden odczyt,
po jednym bajcie, porcjami po 7 bajtów; XML-019). Dotąd fuzzer podawał wejście jednym odczytem i dlatego nie znalazł
błędu deklaracji XML czytanej porcjami (KI-13, znaleziony przy wydzielaniu czytnika do goxmlgo). Przebieg sprawdzający
na Macu (zasilanie sieciowe, `-parallel 2`): 100 s, bez błędu. Poprawka zmienia kod biblioteki, dlatego kampania
K5 biegnie na `v0.4.1` (wyżej).

## Czytnik w goxmlgo (2026-11-27)

Od v0.5.0 goxsdgo czyta dokumenty czytnikiem z `github.com/polestorm/goxmlgo` (ADR 0014). `FuzzReader` i jego
wejścia regresji są w goxmlgo i tam liczą się jego godziny; w goxsdgo zostaje 6 fuzzerów (czytnik dalej dostaje
wejścia pośrednio przez `FuzzValidate` i `FuzzCompile`). Paczka `tools/fuzz -pack` nie zawiera już zestawu XML
Conformance.

## Zlecenie na Synology (2026-11-27): kandydat z goxmlgo

Paczka `985c49f` (v0.4.1) została wycofana z kolejki przed startem (2026-11-27 08:49): przełączenie na goxmlgo
zmienia kod biblioteki (wersja w `go.mod`), więc jej godziny nie liczyłyby się dla wydania z goxmlgo. Zamiast niej
paczka z `ae99efe` (czytnik z goxmlgo v0.2.0) w `~/fuzz/goxsdgo/ae99efe/`, ustawiona 2026-11-27 08:49: 1440 min
(24 h, 6 fuzzerów po 240 min), 3 workery, `nice -n 19`. Ruszy po zadaniach `gohighlightgo`, `gomermaidgo`, `goxmlgo`
i `gozipgo` (kolejność wyznacza blokada). Po zakończeniu: skopiować
`~/fuzz/goxsdgo/ae99efe/fuzzpack/work/journal.tsv` i `go -C tools/fuzz run . -root ../.. -import journal.tsv`,
potem zbudować pakiet dowodów.

## Zlecenie na Synology (2026-11-28): kandydat v0.6.0

Procesy kolejki czekające na NAS-ie przepadły przy jego restartach (2026-11-27 ok. 13:24 i 2026-11-28 ok. 04:46);
paczka `ae99efe` nie ruszyła i została wycofana (2026-11-28 12:34, katalog usunięty): v0.6.0 zmienia kod biblioteki
(goxmlgo v0.5.0, `go 1.26`, `DocumentLimits.MaxNamespaces`, ADR 0015), więc jej godziny nie liczyłyby się dla
następnego wydania. Zamiast niej paczka z `72166c9` w `~/fuzz/goxsdgo/72166c9/`, ustawiona 2026-11-28 12:34:
1440 min (24 h, 6 fuzzerów po 240 min), 3 workery, `nice -n 19`, za zadaniem `gozipgo/3bb5a06`. Po zakończeniu:
skopiować `~/fuzz/goxsdgo/72166c9/fuzzpack/work/journal.tsv` i `go -C tools/fuzz run . -root ../.. -import
journal.tsv`, potem zbudować pakiet dowodów. Przy kolejnym restarcie NAS-a zadanie trzeba ustawić ponownie
(`grep goxsdgo ~/fuzz/queue.log`, `ps … | grep queue.sh`).

## Wynik kampanii na Synology (2026-11-29 06:18 – 2026-11-30 06:18)

Zadanie ruszyło 2026-11-29 06:18 i skończyło się 2026-11-30 06:18 (`rc=0`): 6 przebiegów, 24,0 h zegarowo na
Synology (Celeron J4125, 3 workery), 4 900 896 467 wykonań, 0 błędów, na kodzie biblioteki v0.6.0 (`72166c9`).
Sprostowanie (2026-12-04): binarki paczki nie miały instrumentacji pokrycia (każdy dziennik fuzzera zaczyna się od
„not built with coverage instrumentation”), więc ta kampania nie spełnia K5, choć tak ją opisał commit `2049965`;
kampania z instrumentacją na tym samym kodzie (niżej) znalazła dwa błędy. Następne kampanie idą na Mac mini M5 Pro (pierwszy
wybór od 2026-11-30), Synology jest zapasem.

| Data | Commit | Pakiet | Fuzzer | Czas | Wykonania | Wynik |
|---|---|---|---|---|---|---|
| 2026-11-29 06:18 | `72166c9` | ./internal/datatypes | `FuzzDecimal` | 4h0m0s | 1470519052 | ok (Synology, bez instrumentacji) |
| 2026-11-29 10:18 | `72166c9` | ./internal/datatypes | `FuzzLexical` | 4h0m0s | 1093322997 | ok (Synology, bez instrumentacji) |
| 2026-11-29 14:18 | `72166c9` | ./internal/regex | `FuzzRegexTranslate` | 4h0m1s | 907409806 | ok (Synology, bez instrumentacji) |
| 2026-11-29 18:18 | `72166c9` | ./internal/schema | `FuzzContentModel` | 4h0m0s | 1085091509 | ok (Synology, bez instrumentacji) |
| 2026-11-29 22:18 | `72166c9` | ./xsd | `FuzzCompile` | 4h0m0s | 150071530 | ok (Synology, bez instrumentacji) |
| 2026-11-30 02:18 | `72166c9` | ./xsd | `FuzzValidate` | 4h0m3s | 194481573 | ok (Synology, bez instrumentacji) |

## Kampania na M5 Pro z instrumentacją pokrycia (2026-12-03): błąd w `FuzzLexical`

Pierwsza kampania goxsdgo z binarkami zbudowanymi z `-fuzz` (z instrumentacją pokrycia): zadanie
`~/fuzz/goxsdgo/2049965` na stacji M5 Pro (Apple M5 Pro, 15 rdzeni, darwin/arm64, go1.26.6), sześć fuzzerów
jednocześnie, każdy 2 procesy × 12 h = 24 h rdzenia, start 2026-12-03 14:53. Według reguł rodziny kampanie na
Synology do 2026-11-30 (w tym ta z `72166c9` wyżej) biegły bez instrumentacji, więc mutowały ziarna na ślepo.

`FuzzLexical` zatrzymał się po 13 min (13 675 529 wykonań): `PT100000000000000000000S` jest poprawnym
`duration`, ale jego postać kanoniczna `P1157407407407407DT9H46M40S` ma 16 cyfr dni, więc nasz własny limit pól
(ADR 0005, pkt 6) jej nie przyjmował. Poprawka w `DurationValue.String`: ponad 999999999999999 dni zapis podaje
same sekundy, a lata ponad limit dopełnia miesiącami; wejście regresji
`internal/datatypes/testdata/fuzz/FuzzLexical/7c59586d5f0c1a3e`, przypadki w `TestImplementationLimits`
(DT-018), opis w `docs/known-issues.md` (KI-14). Krótki przebieg sprawdzający po poprawce (lokalnie, 90 s,
2 procesy, 2,4 mln wykonań) bez błędu.

`FuzzRegexTranslate` przerwał się po 2 h 36 min („fuzzing process hung or terminated unexpectedly”) na wzorcu
`((0|000|000|000{1111117}){73})`: 30 znaków, a kompilacja RE2 zajmowała 10,4 GB pamięci i ok. 7 s, także przez
`xsd.Compile` ze schematem z takim aspektem `pattern` (KI-15). Limit 1 MiB tekstu RE2 nie łapał tego przypadku: tekst
po tłumaczeniu ma 894 KB, ale każde `X{1000}` to w programie 1000 kopii X, a zewnętrzny licznik kopiuje całość 73
razy. Poprawka w `internal/regex`: przed `regexp.Compile` szacujemy rozmiar programu RE2 na drzewie
`regexp/syntax` (licznik razy rozmiar poddrzewa) i ponad 2^20 instrukcji (ok. 300 MB) zwracamy `regex-too-large`
(RE-011); sam fuzzer kompiluje odtąd przez `Compile`, nie przez `regexp.Compile` na wyniku `Translate`. Wejście
regresji `internal/regex/testdata/fuzz/FuzzRegexTranslate/8df9dde3f7398b92`, przypadki w
`TestLargeQuantifiers` (także limit zaalokowanej pamięci).

Pozostałe cztery fuzzery przeszły po 12 h na 2 procesach (`run.sh` stacji uruchamia sześć fuzzerów naraz). Kod
biblioteki `2049965` to kod v0.6.0, więc dwa błędy dotyczą v0.6.0: K5 dla v0.6.0 nie jest spełnione (KI-4 wraca do
otwartych), a godziny liczymy od nowa od commitu z obiema poprawkami.

| Data | Commit | Pakiet | Fuzzer | Czas | Wykonania | Wynik |
|---|---|---|---|---|---|---|
| 2026-12-03 14:53 | `2049965` | ./internal/datatypes | `FuzzLexical` | 13m3s | 13675529 | **błąd**: FAIL rc=1 input=internal/datatypes/testdata/fuzz/FuzzLexical/7c59586d5f0c1a3e log=/Users/storm/fuzz/goxsdgo/2049965/work/logs/20261203-145344-internal-datatypes-FuzzLexical.log (M5 Pro, 2 procesy) |
| 2026-12-03 14:53 | `2049965` | ./internal/regex | `FuzzRegexTranslate` | 2h36m9s | 512191187 | **błąd**: FAIL rc=1 input=internal/regex/testdata/fuzz/FuzzRegexTranslate/8df9dde3f7398b92 log=/Users/storm/fuzz/goxsdgo/2049965/work/logs/20261203-145344-internal-regex-FuzzRegexTranslate.log (M5 Pro, 2 procesy) |
| 2026-12-03 14:53 | `2049965` | ./internal/datatypes | `FuzzDecimal` | 12h0m0s | 3112511268 | ok (M5 Pro, 2 procesy) |
| 2026-12-03 14:53 | `2049965` | ./xsd | `FuzzValidate` | 12h0m0s | 1723875038 | ok (M5 Pro, 2 procesy) |
| 2026-12-03 14:53 | `2049965` | ./xsd | `FuzzCompile` | 12h0m0s | 1723664601 | ok (M5 Pro, 2 procesy) |
| 2026-12-03 14:53 | `2049965` | ./internal/schema | `FuzzContentModel` | 12h0m0s | 2156829816 | ok (M5 Pro, 2 procesy) |

## Kampania K5 na kandydacie `7c25128` (KI-14 i KI-15 poprawione)

Zlecona 2026-12-04 na M6 (kolejka stacji wolna od ok. 05:41 2026-12-05; M5 Pro miał w kolejce zadania do ok.
07:40): sześć fuzzerów naraz, każdy 1 proces przez 24 h zegarowo, czyli 24 h rdzenia na fuzzer. Zadanie składa
`fuzzboard/mkjob.sh` z commitu, który zmienia tylko dokumentację względem `7c25128`; binarki z `-fuzz=Fuzz`.

`FuzzLexical` zatrzymał się po 41 min: `0001-01-01T00:00:00+10:00` jest poprawnym `dateTime`, ale po sprowadzeniu
do UTC dawał wartość i postać kanoniczną w roku `0000`, którego XSD 1.0 nie ma (przed `0001` jest `-0001`, 3.2.7),
więc goxsdgo nie przyjmowało własnej postaci kanonicznej (KI-16). Poprawka: arytmetyka dat (`addDays`) pomija rok 0,
a chwila porównania (`instant`) nie liczy jego 366 dni; `TestNoYearZero` (DT-008), wejście regresji
`internal/datatypes/testdata/fuzz/FuzzLexical/66f1d28811fdb6ab`. Pozostałe pięć fuzzerów przeszło 24 h bez błędu.
Poprawka zmienia kod biblioteki, więc te godziny nie liczą się do K5 kandydata z poprawką; nowa kampania od commitu
z KI-16.

| Data | Commit | Pakiet | Fuzzer | Czas | Wykonania | Wynik |
|---|---|---|---|---|---|---|
| 2026-12-05 05:42 | `c12e464` | ./internal/datatypes | `FuzzLexical` | 41m10s | 34423419 | **błąd**: FAIL rc=1 input=internal/datatypes/testdata/fuzz/FuzzLexical/66f1d28811fdb6ab log=/Users/storm/fuzz/goxsdgo/c12e464/work/logs/20261205-054204-internal-datatypes-FuzzLexical.log (M6, 1 proces) |
| 2026-12-05 05:42 | `c12e464` | ./internal/datatypes | `FuzzDecimal` | 24h0m0s | 4107477930 | ok (M6, 1 proces) |
| 2026-12-05 05:42 | `c12e464` | ./xsd | `FuzzValidate` | 24h0m0s | 1945569151 | ok (M6, 1 proces) |
| 2026-12-05 05:42 | `c12e464` | ./internal/regex | `FuzzRegexTranslate` | 24h0m0s | 2945206209 | ok (M6, 1 proces) |
| 2026-12-05 05:42 | `c12e464` | ./internal/schema | `FuzzContentModel` | 24h0m0s | 2795268506 | ok (M6, 1 proces) |
| 2026-12-05 05:42 | `c12e464` | ./xsd | `FuzzCompile` | 24h0m0s | 1470965721 | ok (M6, 1 proces) |

## Kampania K5 na kandydacie `0ea74f9` (KI-14, KI-15 i KI-16 poprawione)

Zlecona 2026-12-06 na M5 Pro (wszystkie stacje wolne): sześć fuzzerów naraz, każdy 2 procesy przez 12 h, czyli
24 h rdzenia na fuzzer (12 procesów, limit stacji). Zadanie składa
`fuzzboard/mkjob.sh` z commitu, który zmienia tylko dokumentację względem `0ea74f9`; binarki z `-fuzz=Fuzz`.

Wszystkie sześć fuzzerów przeszło 12 h zegarowo na 2 procesach bez błędu (24 h rdzenia na fuzzer, 1,5–3,5 mld
wykonań), dzienniki zaczynają się od „gathering baseline coverage”, nowych wejść błędu brak. K5 spełnione dla
kandydata `0ea74f9`; KI-4 zamknięte.

| Data | Commit | Pakiet | Fuzzer | Czas | Wykonania | Wynik |
|---|---|---|---|---|---|---|
| 2026-12-06 12:01 | `7c6405e` | ./internal/schema | `FuzzContentModel` | 12h0m1s | 2350008502 | ok (M5 Pro, 2 procesy) |
| 2026-12-06 12:01 | `7c6405e` | ./xsd | `FuzzValidate` | 12h0m1s | 1624010075 | ok (M5 Pro, 2 procesy) |
| 2026-12-06 12:01 | `7c6405e` | ./internal/regex | `FuzzRegexTranslate` | 12h0m1s | 2487225412 | ok (M5 Pro, 2 procesy) |
| 2026-12-06 12:01 | `7c6405e` | ./internal/datatypes | `FuzzLexical` | 12h0m1s | 1652833858 | ok (M5 Pro, 2 procesy) |
| 2026-12-06 12:01 | `7c6405e` | ./internal/datatypes | `FuzzDecimal` | 12h0m1s | 3504721213 | ok (M5 Pro, 2 procesy) |
| 2026-12-06 12:01 | `7c6405e` | ./xsd | `FuzzCompile` | 12h0m2s | 1523108327 | ok (M5 Pro, 2 procesy) |

## Kampania K5 na kandydacie `6eccbbd` (v0.7.0 z poprawką KI-17)

Zlecona 2026-12-14 przez `fuzzboard submit goxsdgo 24h all`: sześć fuzzerów, po 24 h rdzenia na fuzzer, z commitu,
który zmienia tylko dokumentację względem `6eccbbd`. Stację, liczbę procesów i wynik zapisujemy po zakończeniu.
KI-17 nie mogło zostać znalezione fuzzingiem: `FuzzRegexTranslate` sprawdza, czy tłumaczenie się kompiluje, a nie czy
zachowuje język wyrażenia.

Wynik: zadanie `goxsdgo-c39dcbd` biegło na pgx1 (linux/arm64, GB10) od 2026-12-14 18:57 do 2026-12-15 09:21: sześć
fuzzerów naraz, każdy 3 procesy przez 14 h 24 min (51 841 s), razem 18 procesów. Liczymy 10 szybkich rdzeni, więc
godziny rdzenia na fuzzer to 14,4 h × 3 × 10/18 = 24 h. Wszystkie sześć przeszło bez błędu (1,3–6,0 mld wykonań,
razem 19,5 mld), dzienniki zaczynają się od „gathering baseline coverage”, ostrzeżenia o braku instrumentacji brak,
nowych wejść błędu brak. K5 spełnione dla kandydata `6eccbbd` (v0.7.1).

| Data | Commit | Pakiet | Fuzzer | Czas | Wykonania | Wynik |
|---|---|---|---|---|---|---|
| 2026-12-14 18:57 | `c39dcbd` | ./xsd | `FuzzValidate` | 14h24m1s | 1486445437 | ok (pgx1 (linux/arm64, GB10), 3 procesy) |
| 2026-12-14 18:57 | `c39dcbd` | ./internal/datatypes | `FuzzLexical` | 14h24m1s | 3094610891 | ok (pgx1 (linux/arm64, GB10), 3 procesy) |
| 2026-12-14 18:57 | `c39dcbd` | ./internal/datatypes | `FuzzDecimal` | 14h24m1s | 5961105723 | ok (pgx1 (linux/arm64, GB10), 3 procesy) |
| 2026-12-14 18:57 | `c39dcbd` | ./internal/regex | `FuzzRegexTranslate` | 14h24m1s | 3944577650 | ok (pgx1 (linux/arm64, GB10), 3 procesy) |
| 2026-12-14 18:57 | `c39dcbd` | ./internal/schema | `FuzzContentModel` | 14h24m1s | 3727183133 | ok (pgx1 (linux/arm64, GB10), 3 procesy) |
| 2026-12-14 18:57 | `c39dcbd` | ./xsd | `FuzzCompile` | 14h24m2s | 1301987392 | ok (pgx1 (linux/arm64, GB10), 3 procesy) |

## Kampania K5 na kandydacie `1ce471f` (v0.8.0, tryb XSD 1.1)

Zlecona 2026-12-20 przez `fuzzboard submit --on` w dwóch zadaniach, po 24 h rdzenia na fuzzer, binarki z `-fuzz=Fuzz`
(każdy dziennik zaczyna się od „gathering baseline coverage”). M5 Pro (`goxsdgo-1ce471f`): `FuzzValidate`,
`FuzzCompile` i fuzzery modułu `xsd11` (`FuzzCompile11`, `FuzzValidate11`, pierwszy raz na stacji), każdy 3 procesy
przez 8 h (12 procesów, limit stacji). pgx1 (`goxsdgo-1ce471f-2`): cztery fuzzery pakietów wewnętrznych, każdy
4 procesy przez 9 h 36 min (16 procesów, liczymy 10 szybkich rdzeni: 9,6 h × 4 × 10/16 = 24 h). Wszystkie osiem
przeszło bez błędu (1,1–4,8 mld wykonań, razem 18,96 mld), nowych wejść błędu brak; pamięć podręczną fuzzingu obu
zadań wyczyszczono. Fuzzery `FuzzCompileV11` i `FuzzValidateV11` przeszły 24 h rdzenia na `f0b73bb`, a kod, który
osiągają, jest w `1ce471f` taki sam (docs/test-log.md). K5 spełnione dla kandydata `1ce471f`.

| Data | Commit | Pakiet | Fuzzer | Czas | Wykonania | Wynik |
|---|---|---|---|---|---|---|
| 2026-12-20 14:54 | `1ce471f` | ./xsd | `FuzzValidate` | 8h0m1s | 1552249664 | ok (M5 Pro, 3 procesy) |
| 2026-12-20 14:54 | `1ce471f` | ./xsd | `FuzzCompile` | 8h0m2s | 1091043119 | ok (M5 Pro, 3 procesy) |
| 2026-12-20 14:54 | `1ce471f` | ./xsd11 | `FuzzCompile11` | 8h0m2s | 1240170973 | ok (M5 Pro, 3 procesy) |
| 2026-12-20 14:54 | `1ce471f` | ./xsd11 | `FuzzValidate11` | 8h0m2s | 1408757807 | ok (M5 Pro, 3 procesy) |
| 2026-12-20 14:54 | `1ce471f` | ./internal/datatypes | `FuzzDecimal` | 9h36m0s | 4845112317 | ok (pgx1 (linux/arm64, GB10), 4 procesy) |
| 2026-12-20 14:54 | `1ce471f` | ./internal/schema | `FuzzContentModel` | 9h36m0s | 2953880105 | ok (pgx1 (linux/arm64, GB10), 4 procesy) |
| 2026-12-20 14:54 | `1ce471f` | ./internal/datatypes | `FuzzLexical` | 9h36m0s | 2520518528 | ok (pgx1 (linux/arm64, GB10), 4 procesy) |
| 2026-12-20 14:54 | `1ce471f` | ./internal/regex | `FuzzRegexTranslate` | 9h36m0s | 3352392337 | ok (pgx1 (linux/arm64, GB10), 4 procesy) |

## K5 campaign on candidate `e7457f5` (v0.9.0, XPath limits per document)

Submitted 2026-12-30 with `fuzzboard submit` in two jobs, 24 core-hours per fuzzer, test binaries built with
`-fuzz=Fuzz` (every log starts with "gathering baseline coverage"). M5 Pro (`goxsdgo-e7457f5`, Go 1.26.6): the six
fuzzers of the packages `xsd` and `xsd11`, 2 processes each for 12 h (12 processes, the station limit). P16
(`goxsdgo-e7457f5-2`, Go 1.27.5): the four fuzzers of the internal packages, 4 processes each for 12 h (16 processes;
only the 8 fast cores count: 12 h × 4 × 8/16 = 24 h). All ten passed without failure (1.24–2.55 billion executions,
15.64 billion in total), no new failing inputs; the fuzzing caches of both jobs were cleared. K5 met for candidate
`e7457f5`.

| Date | Commit | Package | Fuzzer | Time | Executions | Result |
|---|---|---|---|---|---|---|
| 2026-12-30 16:40 | `e7457f5` | ./xsd | `FuzzValidate` | 12h0m1s | 1542012492 | ok (M5 Pro, 2 processes) |
| 2026-12-30 16:40 | `e7457f5` | ./xsd | `FuzzCompile` | 12h0m1s | 1567058701 | ok (M5 Pro, 2 processes) |
| 2026-12-30 16:40 | `e7457f5` | ./xsd | `FuzzValidateV11` | 12h0m1s | 1312047429 | ok (M5 Pro, 2 processes) |
| 2026-12-30 16:40 | `e7457f5` | ./xsd | `FuzzCompileV11` | 12h0m1s | 1335676632 | ok (M5 Pro, 2 processes) |
| 2026-12-30 16:40 | `e7457f5` | ./xsd11 | `FuzzValidate11` | 12h0m1s | 1329579187 | ok (M5 Pro, 2 processes) |
| 2026-12-30 16:40 | `e7457f5` | ./xsd11 | `FuzzCompile11` | 12h0m2s | 1244501766 | ok (M5 Pro, 2 processes) |
| 2026-12-30 13:47 | `e7457f5` | ./internal/datatypes | `FuzzDecimal` | 12h0m1s | 2545602564 | ok (P16 (linux/amd64, i9-13980HX), 4 processes) |
| 2026-12-30 13:47 | `e7457f5` | ./internal/datatypes | `FuzzLexical` | 12h0m1s | 1243359013 | ok (P16 (linux/amd64, i9-13980HX), 4 processes) |
| 2026-12-30 13:47 | `e7457f5` | ./internal/schema | `FuzzContentModel` | 12h0m1s | 1850320215 | ok (P16 (linux/amd64, i9-13980HX), 4 processes) |
| 2026-12-30 13:47 | `e7457f5` | ./internal/regex | `FuzzRegexTranslate` | 12h0m1s | 1666565499 | ok (P16 (linux/amd64, i9-13980HX), 4 processes) |

## K5 campaign on candidate `7377d6a` (v0.10.0, module `xsd11` on goxpath3go v0.4.0)

Submitted 2027-01-01 with `fuzzboard submit`, 24 core-hours per fuzzer, test binaries built with `-fuzz=Fuzz` (every
log starts with "gathering baseline coverage"). Only the two fuzzers of the module `xsd11` ran: since `e7457f5` the
core is unchanged (the difference is in `xsd11`, tools, documents and `.gitignore`), so the eight fuzzers of the
core keep their 24 core-hours from the campaign on `e7457f5` (rule above). M5 Pro (`goxsdgo-7377d6a`, Go 1.27.5):
6 processes each for 4 h (12 processes, the station limit). Both passed without failure (2.45 billion executions),
no new failing inputs; the fuzzing cache was cleared. K5 met for candidate `7377d6a`.

| Date | Commit | Package | Fuzzer | Time | Executions | Result |
|---|---|---|---|---|---|---|
| 2027-01-01 11:48 | `7377d6a` | ./xsd11 | `FuzzValidate11` | 4h0m1s | 1266320688 | ok (M5 Pro, 6 processes) |
| 2027-01-01 11:48 | `7377d6a` | ./xsd11 | `FuzzCompile11` | 4h0m2s | 1187066290 | ok (M5 Pro, 6 processes) |
