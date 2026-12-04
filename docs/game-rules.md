# Game rules

What The Flag asks about the 197 countries of the quiz pool. They are the 193 UN members, Vatican City, Palestine, Kosovo and Taiwan.
Its names, capitals and flags imply no political position.

## Questions

- A question asks about one target country and shows four options; exactly one is correct.
- A NOT question shows three options that hold the relation; the correct one does not. A pill marks it: NOT in English, KEIN, KEINE or NICHT in German.
- A question type pairs a prompt with an answer. Its tier is the higher rank of its two subjects, plus 2 when neither is the name. A NOT type adds 1.
- Subject ranks: flag, name and continent 1; capital 2; neighbour 3; official language 4.
- Higher subject ranks: currency 5; calling code 7; regional language 8.

| Tier | Question types (prompt → answer)                                                                    |
| ---- | --------------------------------------------------------------------------------------------------- |
| 1    | flag → name, name → flag, name → continent                                                          |
| 2    | name → capital, capital → name, continent → NOT name                                                |
| 3    | name → neighbour, flag → continent                                                                  |
| 4    | name → official language, name → NOT neighbour, capital → continent, flag → capital, capital → flag |
| 5    | name → currency, currency → name, name → NOT official language, capital → neighbour                 |
| 6    | currency → NOT name, flag → official language, capital → official language, capital → NOT neighbour |
| 7    | name → calling code, calling code → name, flag → currency, capital → currency                       |
| 8    | regional language → name                                                                            |
| 9    | calling code → capital, calling code → neighbour                                                    |
| 10   | calling code → NOT neighbour                                                                        |

## Levels

A run climbs one level every five questions. The player never sees the level.

| Level | Questions | Type tiers | Wrong options first from | NOT maximum in five |
| ----- | --------- | ---------- | ------------------------ | ------------------- |
| 1     | 1–5       | 1          | the continent            | 0                   |
| 2     | 6–10      | 1–2        | the continent            | 0                   |
| 3     | 11–15     | 1–3        | the continent            | 0                   |
| 4     | 16–20     | 1–4        | the subregion            | 0                   |
| 5     | 21–25     | 1–5        | the subregion            | 1                   |
| 6     | 26–30     | 2–6        | the subregion            | 1                   |
| 7     | 31–35     | 3–7        | the subregion            | 1                   |
| 8     | 36–40     | 4–8        | the subregion            | 1                   |
| 9     | 41–45     | 5–9        | the subregion            | 1                   |
| 10    | 46+       | 4–10       | the subregion            | 2                   |

- Type weights: 3 for the level's own tier, 2 one tier away, 1 further. Level 10 weighs every type 1.
- The target is drawn uniformly among the cycle's open countries the type can ask about. When none fits, the window goes.
- No type comes twice in a row. No language or currency is the correct answer twice within eight questions.
- Five consecutive questions hold at most the level's NOT maximum, and no NOT follows another.
- These rules yield only when no other type or target fits.
- A run moves through the pool in cycles, with no target twice per cycle. No new cycle opens on the previous target.

## Options

- Wrong options are drawn group by group, at random within a group.
- Levels 1 to 3: the target's continent, then the pool. From level 4: its subregion, its continent, then the pool.
- Neighbour answers at every level: the neighbours' neighbours, the subregion, the continent, then the pool.
- A continent of fewer than eight countries counts as the pool. A value option belongs to the best group of any holder.
- No wrong option is one a player could defend. Examples: a second continent, or a language the target holds with any status.
- No two options show the same text.
- Two flags a player cannot tell apart are a look-alike pair, such as Indonesia and Monaco. They never share a flag question.
- A flag question never offers a look-alike's continent, language or currency as a wrong option.
- Name → capital and capital → name skip a country whose name and capital share a word, such as Guatemala.

### Continents

- A country in two continents, such as Russia or Cyprus, has a main one; the other is never offered.
- A country with integral parts on another continent, such as France with Réunion, also counts there.
- A continent NOT question names a continent the target lies in by no count.

### Languages

- A language has at most one status per country: official, regional or blocked.
- Official: official at national level, or the de facto national language where none is.
- Regional: a curated regional, minority, creole or indigenous language established where it is not official.
- Blocked: a lesser status or a community, such as Arabic in Israel or Welsh in Argentina.
- A language question's wrong options are other countries' official languages, never one the target holds with any status.
- No two options share a language family, such as Hindi and Urdu.
- A NOT language question needs three official languages of distinct families. Montenegro is never asked.
- A regional-language question shows a regional language of the target; no wrong option holds it with any status.

### Currencies

- A currency option shows its unit name without the country, such as Peso or Dollar.
- No two options share a currency family, such as Rupee and Rupiah.
- A country pays with a unit when every currency it has carries that name. A partial holder is never an option.
- A NOT currency question needs three countries of the target's continent paying with the unit.

### Neighbours

- Neighbours share a land border both states agree on. An arguable border is never asked.
- A neighbour question needs one neighbour, a NOT neighbour question three.
- A country sharing a name word with the target, such as South Sudan for Sudan, is never an option.

### Calling codes

- A calling code is the ITU country code, such as +49; the NANP countries share +1.
- A code names a country only when exactly one country holds it and no country uses it in practice.
- A country listed under `callingCodes` in `data/overrides.json`, such as Vatican City, has no calling code in the quiz. The codes it uses never name a country.

## Runs

- A name has 1 to 20 characters after NFKC normalisation and trimming. It holds letters with combining marks, digits, spaces, `_`, `-` and `.`, at least one a letter or digit.
- Names are public on the leaderboard and need not be unique.
- The server serves one question at a time and starts its clock when it serves it.
- A question shows 15 seconds; the server accepts an answer for 2 more seconds.
- An answer within 300 ms counts as wrong.
- A correct answer adds one point. A reload shows the same open question, its clock still running.
- A run ends on a `wrong` answer or a `timeout`. A finished run never changes.

## Result

- A learning card shows the correct option beside the pick and the target's facts.
- A did-you-know card shows one shipped fact or phrase set about the target, with its source.
- With both kinds, each shows half the time. The run id picks the card, so a reload keeps it.

## Sharing

- A finished run with a score above 0 can be shared as a share link.
- The link shows the name and score of an ended, visible run and starts a fresh, independent run.
- A hidden, unknown, unfinished or score-0 run's link names nobody; its page still starts a run.
- In chats, the link previews the sharer's name, the score and the score one above it.

## Leaderboard

- One global leaderboard shows the top 100 players by their best visible ended run.
- Order: score descending, then earlier end. Equal scores share a rank: 1, 1, 3.
- A player appears once, under that run's name. A finished run shows its global rank.
- Only the owner hides runs: every run the player has at that moment; a later run is visible again.
