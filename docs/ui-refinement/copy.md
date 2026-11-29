# Copy

Every string the UI refinement adds, changes or removes, in German and English.
A string not listed here stays as [../redesign/copy.md](../redesign/copy.md) has it.
All strings live in a feature's `messages.ts`, as today.

## The ask

One word per answer kind. It replaces the visible question sentence.

| Key | de | en |
| --- | --- | --- |
| `ask.flag` | Flagge? | Flag? |
| `ask.name` | Land? | Country? |
| `ask.capital` | Hauptstadt? | Capital? |
| `ask.region` | Kontinent? | Continent? |
| `ask.currency` | Währung? | Currency? |
| `ask.language` | Amtssprache? | Official language? |
| `ask.calling_code` | Vorwahl? | Calling code? |
| `ask.neighbour` | Nachbar? | Neighbour? |

A NOT question shows a pill and a rest. `{prompt}` is the prompt's label in the reader's locale.

| Types | Pill, de | Rest, de | Pill, en | Rest, en |
| --- | --- | --- | --- | --- |
| `name_not_neighbour`, `capital_not_neighbour`, `calling_code_not_neighbour` | KEIN | Nachbar? | NOT | a neighbour? |
| `name_not_language` | KEINE | Amtssprache? | NOT | an official language? |
| `currency_not_name` | KEIN | {prompt}-Land? | NOT | using the {prompt}? |
| `region_not_name` | NICHT | in {prompt}? | NOT | in {prompt}?, with "the Americas" for Americas |

- The 29 `questions` sentences stay. Each is the accessible name of its ask.
- `notPill` goes; the pill word comes from the table above.

## Kind labels

Accessible names of the prompt glyphs and the fact glyphs. The fact labels exist today.

| Key | de | en |
| --- | --- | --- |
| `kind.flag` | Flagge | Flag |
| `kind.name` | Land | Country |
| `kind.capital`, today `factCapital` | Hauptstadt | Capital |
| `kind.region`, today `factRegion` | Kontinent | Continent |
| `kind.currency`, today `factCurrencies` | Währung, Währungen | Currency, Currencies |
| `kind.language`, today `factLanguages` | Amtssprache, Amtssprachen | Official language, Official languages |
| `kind.calling_code`, today `factCallingCode` | Landesvorwahl | Country calling code |
| `kind.neighbour`, today `factNeighbours` | Nachbarland, Nachbarländer | Neighbour, Neighbours |

## Home and share page

| Key | de | en | Note |
| --- | --- | --- | --- |
| `rules` | 15 Sekunden pro Frage. Ein Fehler beendet das Spiel. | 15 seconds per question. One miss ends the game. | Replaces `rule1`, `rule2`, `rule3` |
| `nameLabel` | Name | Name | Was "Dein Name", "Your name" |
| `namePublic` | steht öffentlich in der Rangliste | shows publicly on the leaderboard | Moves onto the label row; lower case, no full stop |
| `record` | Rekord | Record | Replaces `yourRecord` |
| `rank` | Platz | Rank | Replaces `worldRankMeta` |
| `sharedScore` | Geschafft | Reached | Share page, the sharer's score |
| `yourTarget` | Dein Ziel | Your target | Share page, `dareTarget(score)` |

`headline`, `namePlaceholder`, `start`, `play`, `accept`, `challengedBy` and the hold labels stay.

## Play

| Key | de | en | Note |
| --- | --- | --- | --- |
| `timedOut` | Zeit abgelaufen | Time's up | Stays; now shows in the ask slot |
| `tooFastShort` | Zu schnell | Too fast | New; shows in the ask slot |
| `recordBeaten` | Rekord geschlagen | Record beaten | New; accessible name of the trophy once beaten |

`toastRecord`, `correct`, `wrong` and `tooFast` stay for the `role=status` region and are not shown.

## Result

| Key | de | en | Note |
| --- | --- | --- | --- |
| `headRecord` | Neuer Rekord | New record | Loses its exclamation mark; a first record uses it too |
| `before` | Vorher | Before | The previous record on a record result |
| `rank` | Platz | Rank | The stat pair's rank cell, as on home |
| `missedLabel` | Die verpasste Frage | The missed question | Accessible name of the learning card |
| `scoreSpoken` | {n} richtig in Folge | {n} correct in a row | Accessible name of the big score |
| `phrasesLabel` | Wörter auf {language} | Words in {language} | Accessible name of the phrases heading |
| `source` | Quelle: {source} | Source: {source} | Stays |
| `dykTitle` | Wusstest du? | Did you know? | Stays; the fact kind only |

`playAgain`, `shareRun`, `shareRecord`, the `phrase*` meanings and `learnCorrect` and `learnPick` stay.

## Share sheet

`sheetTitle`, `shareNative`, `copy`, `copied`, `close`, `storyShare`, `storySave`, `storyAlt` and `shareText` stay.
The share feature's `inARow` and `target` stay for the story image.
`shareNative` loses its ellipsis: "Teilen", "Share".

## Leaderboard

| Key | de | en | Note |
| --- | --- | --- | --- |
| `yourRecord` | Dein Rekord | Your record | Replaces the pinned row |
| `yourRank` | Dein Platz | Your rank | Replaces the pinned row |

`title`, `youSuffix`, `empty`, `loading` and `retry` stay.

## Footer and credits page

| Key | de | en |
| --- | --- | --- |
| `creditsLink` | Daten & Lizenzen | Data & licences |
| `creditsIntro` | What The Flag baut auf offenen Daten auf. Danke an alle, die sie pflegen. | What The Flag is built on open data. Thanks to everyone who maintains it. |
| `sourcesTitle` | Quellen | Sources |
| `licenceTitle` | Lizenz | Licence |
| `licenceText` | Die Spieldaten stehen unter der ODbL 1.0, der Code unter der MIT-Lizenz. | The game data is under the ODbL 1.0, the code under the MIT licence. |
| `noticeLink` | Alle Angaben im Detail | All details |
| `legalTitle` | Impressum und Datenschutz | Imprint and privacy |

The footer's first link is the owner's name, "Nico Gräf", and needs no string.

The sources, from [NOTICE](../../NOTICE):

| Source | de | en | Licence |
| --- | --- | --- | --- |
| mledoze/countries | Länderdaten | Country data | ODbL 1.0 |
| Wikidata | Hauptstädte und Geografie | Capitals and geography | CC0 1.0 |
| Unicode CLDR | Namen von Ländern und Sprachen | Names of countries and languages | Unicode 3.0 |
| Wikipedia | Fakten | Facts | CC BY-SA 4.0 |
| Wiktionary | Wörter | Words | CC BY-SA 4.0 |
| flag-icons | Flaggen | Flags | MIT |

## Removed

| Keys | Why |
| --- | --- |
| `rule1`, `rule2`, `rule3` | One rule sentence |
| `yourRecord`, `worldRankMeta`, `changeName`, `playingAs` | The stat pair and the always-visible name field |
| `holdHintStart`, `holdHint`, `holding` | No hold hint |
| `recordIn`, `recordTied`, `recordNew` | No gap line in play |
| `notPill` | The pill word comes with the ask |
| `learnTitle`, `sentences`, `learnTimeout`, `learnTooFast` | The learning card has no title and no sentence |
| `headFirst`, `headTied`, `headNearMiss`, `headTimeout`, `headOver`, `headCompleted` | No result headline except the record |
| `scoreLine`, `scoreWorldRank`, `scoreBestRank`, `recordLine`, `gapToRecord` | The stat pair; no gap bar |
| `sheetBody` | The sheet title says it |
| `phrasesTitle`, `phrasesLanguage` | The language name heads the phrases |
| `subWorld`, `pinnedYou` | No leaderboard subtitle, no pinned row |
| `credits` | The credits page |
