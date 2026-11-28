# Copy

Every user-facing string of the redesign in German and English.
Strings go into the feature `messages.ts` files built with `defineMessages` (AGENTS.md). Generic error codes stay in `src/lib/i18n/error-messages.ts`.
`{n}`, `{name}` and similar are parameters. "(sr)" marks screen-reader-only text.

## Keys that stay

These keys keep their current text. Everything else in these files is replaced by the tables below.

| File | Keys |
| --- | --- |
| `src/app/messages.ts` | `brand`, `leaderboard`, `switchLocale`, `switchLocaleShort`, `credits`, `notFound`, `backHome` |
| `src/features/play/messages.ts` | `nameLabel`, `questions` (one sentence per type id), `flag`, `flagOption`, `timeLeft`, `seconds`, `secondsShort`, `correct`, `tooFast`, `correctAnswer`, `yourAnswer`, `loading`, `retry`, `errors` |
| `src/features/leaderboard/messages.ts` | `empty`, `loading`, `retry` |
| `src/lib/i18n/error-messages.ts` | every key |

- `errors.invalid_name` is the name validation message.
- `credits` is the data credit line. `switchLocaleShort` is the visible switch label, `switchLocale` its accessible name.

## Shared

| Key | de | en |
| --- | --- | --- |
| namePublic | Erscheint öffentlich in der Rangliste. | Appears publicly on the leaderboard. |
| namePlaceholder | z. B. Kim | e.g. Kim |
| changeName | Name ändern | Change name |
| playingAs | als {name} | as {name} |
| holdToStart (coarse pointer) | Halten zum Starten | Hold to start |
| start (fine pointer) | Starten | Start |
| holdToAccept (coarse pointer) | Halten zum Annehmen | Hold to accept |
| accept (fine pointer) | Annehmen | Accept |
| holdHintStart | So antwortest du auch: halten, bis der Balken voll ist. | That's how you answer too: hold until the bar fills. |

## Home

| Key | de | en |
| --- | --- | --- |
| headline | Wie weit kommst du? | How far can you get? |
| rule1 | 15 Sekunden pro Frage | 15 seconds per question |
| rule2 | Alle 5 Fragen wird es schwerer | Harder every 5 questions |
| rule3 | Ein Fehler und es ist vorbei | One miss and it's over |
| yourRecord | Dein Rekord | Your record |
| worldRankMeta | Dein bester Platz: {rank} weltweit | Your best rank: {rank} worldwide |
| play | Spielen | Play |

## Rank names

One neutral rank per level. The label reads "Level {n} · {rank}".

| Level | de | en |
| --- | --- | --- |
| 1 | Neuling | Newcomer |
| 2 | Tourist:in | Tourist |
| 3 | Wanderer:in | Wanderer |
| 4 | Pfadfinder:in | Pathfinder |
| 5 | Entdecker:in | Explorer |
| 6 | Abenteurer:in | Adventurer |
| 7 | Weltenbummler:in | Globetrotter |
| 8 | Navigator:in | Navigator |
| 9 | Kartograf:in | Cartographer |
| 10 | Legende | Legend |

## Play

| Key | de | en |
| --- | --- | --- |
| level | Level {n} · {rank} | Level {n} · {rank} |
| levelPosition (sr) | Frage {k} von 5 | Question {k} of 5 |
| streak (sr) | {n} richtig | {n} correct |
| recordIn | Rekord in {n} | Record in {n} |
| recordTied | Rekord eingestellt | Record tied |
| recordNew | Neuer Rekord | New record |
| notPill (NOT questions, hidden from screen readers) | NICHT | NOT |
| answerHow (sr, `aria-describedby`) | Auf dem Touchscreen halten, sonst klicken oder Enter drücken. | Hold on a touch screen; otherwise click or press Enter. |
| holdHint (touch, first three questions of the first run) | Antwort halten, bis der Balken voll ist | Hold your answer until the bar fills |
| holding | Festhalten … | Keep holding … |
| wrong | Leider falsch | Not quite |
| timedOut | Zeit abgelaufen | Time's up |
| resultSoon | Gleich siehst du dein Ergebnis … | Your result is coming … |
| nextSoon (only after 500 ms of loading) | Nächste Frage kommt … | Next question … |
| toastRecord | Neuer Rekord! | New record! |
| toastLevel | Level {n} erreicht: {rank} | Level {n} reached: {rank} |
| resumed | Willkommen zurück. Die Uhr lief weiter. | Welcome back. The clock kept running. |
| offline | Keine Verbindung. Wir senden deine Antwort gleich. | No connection. We'll send your answer shortly. |
| offlineRetry | Jetzt senden | Send now |
| sending (sr) | wird gesendet | sending |

## Learning card

| Key | de | en |
| --- | --- | --- |
| learnTitle | Merk dir das | Remember this |
| learnCorrect | Richtig | Correct |
| learnPick | Deine Wahl | Your pick |
| factCapital | Hauptstadt | Capital |
| factRegion | Kontinent | Continent |
| factLanguages (1) | Amtssprache | Official language |
| factLanguages (n) | Amtssprachen | Official languages |
| factCurrencies (1) | Währung | Currency |
| factCurrencies (n) | Währungen | Currencies |
| factCallingCode (when the target has one) | Landesvorwahl | Calling code |
| factNeighbours (1, when the target has any) | Nachbarland | Neighbour |
| factNeighbours (n) | Nachbarländer | Neighbours |
| learnTimeout | Zeit abgelaufen. | Time ran out. |
| learnTooFast | Unter 0,3 Sekunden zählt eine Antwort als falsch. | An answer under 0.3 seconds counts as wrong. |

### Learning sentences

The card shows one sentence, picked by type id.

- The "pick" sentence applies when the pick is wrong and `fact.chosenCountry` is set.
- A wrong flag pick gets no sentence: the flag captions already name its country.
- Otherwise the "target" sentence applies.
- A timeout puts `learnTimeout` before the target sentence. A too-fast pick puts `learnTooFast` before it.

Parameters:

| Parameter | Value |
| --- | --- |
| `{target}` | `fact.name` |
| `{chosen}` | `fact.chosenCountry` |
| `{correct}` | the correct option's label |
| `{pick}` | the picked option's label |
| `{prompt}` | the prompt's label |
| `{spokenIn}` | `fact.spokenIn`, joined with `Intl.ListFormat` |
| `{region}` | `fact.region` |
| `{neighbours}` | `fact.neighbours`, joined with `Intl.ListFormat` |
| `{currencies}` | `fact.currencies`, joined with `Intl.ListFormat` |
| `{languages}` | `fact.languages`, joined with `Intl.ListFormat` |

Article rule: a country name never follows an article or a preposition.
It stands before a dash or after a colon, as in "Schweiz – Hauptstadt: Bern". German needs an article for names such as "die Schweiz", and the catalogue has none.

| Type id | Pick sentence (de / en) | Target sentence (de / en) |
| --- | --- | --- |
| `flag_name` | — | Diese Flagge gehört zu: {target}. / This flag belongs to: {target}. |
| `name_flag` | — | Die richtige Flagge gehört zu: {target}. / The correct flag belongs to: {target}. |
| `name_region` | — | {target} – Kontinent: {correct}. / {target} – continent: {correct}. |
| `name_capital` | {chosen} – Hauptstadt: {pick}. / {chosen} – capital: {pick}. | {target} – Hauptstadt: {correct}. / {target} – capital: {correct}. |
| `capital_name` | — | {target} – Hauptstadt: {prompt}. / {target} – capital: {prompt}. |
| `flag_region` | — | {target} – Kontinent: {correct}. / {target} – continent: {correct}. |
| `name_currency` | {chosen} – Währung: {pick}. / {chosen} – currency: {pick}. | {target} – Währung: {correct}. / {target} – currency: {correct}. |
| `flag_capital` | {chosen} – Hauptstadt: {pick}. / {chosen} – capital: {pick}. | {target} – Hauptstadt: {correct}. / {target} – capital: {correct}. |
| `capital_flag` | — | {target} – Hauptstadt: {prompt}. / {target} – capital: {prompt}. |
| `name_language` | {chosen} – Amtssprache: {pick}. / {chosen} – official language: {pick}. | {target} – Amtssprache: {correct}. / {target} – official language: {correct}. |
| `capital_region` | — | {target} – Hauptstadt: {prompt}, Kontinent: {correct}. / {target} – capital: {prompt}, continent: {correct}. |
| `flag_currency` | {chosen} – Währung: {pick}. / {chosen} – currency: {pick}. | {target} – Währung: {correct}. / {target} – currency: {correct}. |
| `flag_language` | {chosen} – Amtssprache: {pick}. / {chosen} – official language: {pick}. | {target} – Amtssprache: {correct}. / {target} – official language: {correct}. |
| `capital_currency` | {chosen} – Währung: {pick}. / {chosen} – currency: {pick}. | {target} – Hauptstadt: {prompt}, Währung: {correct}. / {target} – capital: {prompt}, currency: {correct}. |
| `capital_language` | {chosen} – Amtssprache: {pick}. / {chosen} – official language: {pick}. | {target} – Hauptstadt: {prompt}, Amtssprache: {correct}. / {target} – capital: {prompt}, official language: {correct}. |
| `regional_language_name` | — | {prompt} – gesprochen in: {spokenIn}. / {prompt} – spoken in: {spokenIn}. |
| `name_calling_code` | {chosen} – Landesvorwahl: {pick}. / {chosen} – calling code: {pick}. | {target} – Landesvorwahl: {correct}. / {target} – calling code: {correct}. |
| `calling_code_name` | — | {target} – Landesvorwahl: {prompt}. / {target} – calling code: {prompt}. |
| `region_not_name` | {chosen} – Kontinent: {prompt}. / {chosen} – continent: {prompt}. | {target} – Kontinent: {region}. / {target} – continent: {region}. |
| `name_neighbour` | — | {target} – grenzt an: {neighbours}. / {target} – borders: {neighbours}. |
| `name_not_neighbour` | {chosen} – grenzt an: {target}. / {chosen} – borders: {target}. | {target} – grenzt an: {neighbours}. / {target} – borders: {neighbours}. |
| `capital_neighbour` | — | {target} – Hauptstadt: {prompt}, grenzt an: {neighbours}. / {target} – capital: {prompt}, borders: {neighbours}. |
| `capital_not_neighbour` | {chosen} – grenzt an: {target}. / {chosen} – borders: {target}. | {target} – Hauptstadt: {prompt}, grenzt an: {neighbours}. / {target} – capital: {prompt}, borders: {neighbours}. |
| `calling_code_capital` | {chosen} – Hauptstadt: {pick}. / {chosen} – capital: {pick}. | {target} – Landesvorwahl: {prompt}, Hauptstadt: {correct}. / {target} – calling code: {prompt}, capital: {correct}. |
| `calling_code_neighbour` | — | {target} – Landesvorwahl: {prompt}, grenzt an: {neighbours}. / {target} – calling code: {prompt}, borders: {neighbours}. |
| `calling_code_not_neighbour` | {chosen} – grenzt an: {target}. / {chosen} – borders: {target}. | {target} – Landesvorwahl: {prompt}, grenzt an: {neighbours}. / {target} – calling code: {prompt}, borders: {neighbours}. |
| `currency_name` | — | {target} – Währung: {prompt}. / {target} – currency: {prompt}. |
| `currency_not_name` | {chosen} – Währung: {prompt}. / {chosen} – currency: {prompt}. | {target} – Währung: {currencies}. / {target} – currency: {currencies}. |
| `name_not_language` | — | {target} – Amtssprachen: {languages}. / {target} – official languages: {languages}. |

- "—" marks a country answer: the pick is a country, and the payload holds none of its facts.
- With flag options the captions name the pick's country, so the card shows no pick sentence there.
- In a NOT miss the pick holds the relation the question denies. Its pick sentence says so, such as "{pick} – grenzt an: {target}."
- A new type id ships with its row here.

## Result

| Key | de | en |
| --- | --- | --- |
| headCompleted | Du hast die Welt durchgespielt | You've played the whole world |
| headFirst | Dein erster Rekord! | Your first record! |
| headRecord | Neuer Rekord! | New record! |
| headTied | Rekord eingestellt! | Record tied! |
| headNearMiss | So knapp! | So close! |
| headTimeout | Zeit abgelaufen | Time's up |
| headOver | Vorbei! | Game over |
| scoreLine | richtig in Folge · Level {level} | in a row · level {level} |
| scoreWorldRank | Platz {rank} weltweit | rank {rank} worldwide |
| scoreBestRank | bester Platz {rank} | best rank {rank} |
| recordLine | vorher {old} · Level {level} | before {old} · level {level} |
| gapToRecord | Noch {n} bis zum neuen Rekord | {n} more for a new record |
| runStripCompleted (sr) | Dein Lauf: alle {n} richtig | Your run: all {n} correct |
| playAgain | Nochmal | Play again |
| shareRun | Wer schafft mehr als {n}? | Who can beat {n}? |
| shareRecord | Rekord teilen | Share your record |
| shareCompleted | Das muss jeder wissen | Everyone needs to see this |

`recordLine` and `scoreLine` always append " · " and `scoreWorldRank` or `scoreBestRank`.

## Share

| Key | de | en |
| --- | --- | --- |
| sheetTitle | Fordere jemanden heraus | Challenge someone |
| sheetBody | Der Link zeigt deinen Namen und dein Ergebnis. Wer ihn öffnet, startet ein eigenes Spiel. | The link shows your name and score. Whoever opens it starts a game of their own. |
| shareNative | Teilen … | Share … |
| copy | Text und Link kopieren | Copy text and link |
| copied | Kopiert! | Copied! |
| close (sr) | Schließen | Close |
| shareText | {name} schafft {n} in Folge bei What The Flag. Und du?\n{url} | {name} got {n} in a row on What The Flag. Can you beat that?\n{url} |

## Share page

| Key | de | en |
| --- | --- | --- |
| challengedBy | {name} fordert dich heraus | {name} challenges you |
| inARow (under the medallion score) | in Folge | in a row |
| target | Eigenes Spiel, gleiche Regeln. Schaffst du {n}? | Your own game, same rules. Can you get {n}? |

- `target`'s `{n}` is min(score + 1, 197).
- The page reuses `headline`, `namePublic`, `playingAs`, `changeName`, `holdToAccept`, `accept`, `holdToStart` and `start`.
- `share_not_found` gets no user text: a link that names nobody shows `headline`.

## Leaderboard

| Key | de | en |
| --- | --- | --- |
| title | Rangliste | Leaderboard |
| subWorld | Bestes Spiel je Spieler, aller Zeiten | Each player's best game, all time |
| rank | Platz {n} | Rank {n} |
| youSuffix | (du) | (you) |
| pinnedYou | Du | You |

## Follow-ups

These strings ship with their PRD and stay out of `messages.ts` until then.

| PRD | Key | de | en |
| --- | --- | --- | --- |
| [Did you know](../prds/prd-did-you-know.md) | dykTitle | Wusstest du? | Did you know? |
| Did you know | phrasesTitle | Wusstest du? So spricht man in: {country} | Did you know? This is how they talk in: {country} |
| Did you know | phraseHello | Hallo | Hello |
| Did you know | phraseThanks | Danke | Thank you |
| Did you know | phraseBye | Tschüss | Goodbye |
| Did you know | phraseYes | Ja | Yes |
| Did you know | phraseNo | Nein | No |
| Did you know | phrasesLanguage | Sprache: {language} | Language: {language} |
| Did you know | source | Quelle: {source} | Source: {source} |
| [Generated content](../prds/prd-generated-content.md) | credits | Länderdaten: mledoze/countries (ODbL 1.0), Wikidata, Unicode CLDR, Wikimedia Pageviews, Wikipedia, Wiktionary; Flaggen: flag-icons (MIT) | Country data: mledoze/countries (ODbL 1.0), Wikidata, Unicode CLDR, Wikimedia pageviews, Wikipedia, Wiktionary; Flags: flag-icons (MIT) |
| [Story share image](../prds/prd-story-share-image.md) | storyShare | Als Story teilen | Share to your story |
| Story share image | storySave | Story-Bild speichern | Save story image |
| Story share image | storyAlt | Story-Bild: {name} mit {n} in Folge | Story image: {name} with {n} in a row |
| [Installable app](../prds/prd-installable-app.md) | installRow | Als App installieren | Install as an app |
| Installable app | installHide | Ausblenden | Hide |
| Installable app | installSheetTitle | Zum Home-Bildschirm | Add to Home Screen |
| Installable app | installSheetBody | Dann startet What The Flag wie eine App, ohne Browserleiste. | What The Flag then opens like an app, without the browser bar. |
| Installable app | installStep1 | Öffne das Teilen-Menü des Browsers. | Open the browser's share menu. |
| Installable app | installStep2 | Wähle „Zum Home-Bildschirm“. | Choose "Add to Home Screen". |
| Installable app | installStep3 | Tippe auf „Hinzufügen“. | Tap "Add". |

- The story image reads `challengedBy`, `inARow` and `target` from the share page's keys.
- `credits` is a kept key. Its new text replaces the current one when the generated-content PRD ships.
- The [memory hooks](../prds/prd-memory-hooks.md) add no key: hook text comes from the data, in both languages.
- The installable app's offline banner uses the generic error messages and `retry`.

## Formats

- Plurals: a key marked (1) and (n) has a singular and a plural form, chosen by the message function.
- Dates: `Intl.DateTimeFormat(locale, { day: "numeric", month: "short", timeZone: "UTC" })` over the plain date. That gives "28. Nov." and "Nov 28".
- Lists: `Intl.ListFormat(locale, { type: "conjunction" })`.
- German rank names take the gender colon (`Entdecker:in`); Neuling and Legende are neutral already.
