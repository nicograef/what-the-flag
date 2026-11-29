# Game rules

What The Flag asks about the 197 countries of the quiz pool: the 193 UN members, Vatican City, Palestine, Kosovo and Taiwan.
The data comes from open sources, credited in [NOTICE](../NOTICE). Its names, capitals and flags imply no political position.
Terms are defined in [UBIQUITOUS_LANGUAGE.md](UBIQUITOUS_LANGUAGE.md).

## Questions

A question asks about one target country and shows four options; exactly one is correct.
A NOT question shows three options that hold the relation; the correct option is the one that does not. Its sentence and a NICHT/NOT pill on the prompt mark it.
It pairs a prompt attribute with an answer attribute. Each question type has a difficulty tier and a fame cap, the least famous fame tier it asks about at any level:

| Tier | Question types (prompt → answer) | Fame cap |
| --- | --- | --- |
| 1 | flag → name, name → flag, name → continent | 3 |
| 2 | name → capital, capital → name, flag → continent | 3 |
| 3 | name → currency, capital → continent, name → neighbour | 3 |
| 4 | flag → capital, capital → flag, name → official language | 3 |
| 5 | name → calling code, calling code → name | 1 |
| 5 | continent → NOT name | 3 |
| 6 | flag → currency, name → NOT neighbour, currency → name | 3 |
| 7 | capital → currency, capital → neighbour, currency → NOT name | 3 |
| 8 | flag → official language, capital → official language | 3 |
| 8 | calling code → capital, name → NOT official language | 1 |
| 9 | regional language → name | 3 |
| 9 | capital → NOT neighbour | 2 |
| 9 | calling code → neighbour | 1 |
| 10 | calling code → NOT neighbour | 1 |

A run climbs one level every five questions; the server sends the level with every question and the result.

| Level | Questions | Type tiers | Fame ceiling | Wrong options first from | NOT maximum in five |
| --- | --- | --- | --- | --- | --- |
| 1 | 1–5 | 1 | 1 | famous countries of the continent | 0 |
| 2 | 6–10 | 1–2 | 1 | famous countries of the continent | 0 |
| 3 | 11–15 | 1–3 | 2 | famous countries of the continent | 0 |
| 4 | 16–20 | 2–4 | 2 | the subregion | 0 |
| 5 | 21–25 | 3–5 | 2 | the subregion | 1 |
| 6 | 26–30 | 4–6 | 3 | the subregion | 1 |
| 7 | 31–35 | 5–7 | 3 | the subregion | 1 |
| 8 | 36–40 | 6–8 | 3 | the subregion | 1 |
| 9 | 41–45 | 7–9 | 3 | the subregion | 1 |
| 10 | 46+ | 8–10 | 3 | the subregion | 2 |

- A level asks the tiers from two below its number up to its number, extended one tier down while that window holds fewer than four types.
- The type is drawn at random from the window, then a target among the unused countries within the level's fame ceiling and the type's fame cap. When none fits, the ceiling goes, then the window; the fame cap always holds.
- No question type comes twice in a row. No language or currency is the correct answer twice within eight consecutive questions.
- A question and the four before it hold at most the level's NOT maximum of NOT questions, and no NOT question follows another. These rules yield only when no other type or target fits.
- Each country has a fame tier: the 50 most-viewed on German Wikipedia over 12 months are tier 1, ranks 51 to 120 tier 2, the rest tier 3. A curated list adjusts some.
- No country is the target twice in one run.
- A NOT question draws its three options that hold the relation through the same groups, the more famous countries first within a group.
- A continent NOT question asks about a continent the target lies in by no count, such as Japan and Africa.
- Wrong options are drawn group by group. At levels 1 to 3 the groups are the target's continent within the fame ceiling, the rest of the continent, then the rest of the pool. From level 4 they are the target's subregion, such as Western Europe or the Caribbean, the rest of the continent, then the rest of the pool.
- A continent of fewer than eight countries counts as the rest of the pool. A continent, language or currency option belongs to the best group of any country holding it.
- No wrong option is one a player could defend as correct, such as a second continent of the target or a language it holds with any status.
- A name → capital or capital → name question skips a target whose name and capital share a word in German or English, such as Guatemala and Guatemala-Stadt.
- Two flags a player cannot tell apart are a look-alike pair, such as Indonesia and Monaco. They never appear in the same flag question.
- A question that shows a flag never offers a continent, language or currency of the target's look-alike as a wrong option.
- No two options of a question show the same text.
- Continents are Africa, Americas, Asia, Europe and Oceania.
- A country that spans or is also counted in a second continent, such as Russia, Turkey or Cyprus, has a main one, the correct option. Its other continent is never offered. A country with integral parts on another continent, such as France with French Guiana and Réunion, also counts there.
- Each language has at most one status in a country: official, regional or blocked.
- A country's official languages are those official at national level, or its de facto national language where none is official. A language question asks for one; its wrong options are official languages of other countries.
- A regional language is a regional, minority, creole or indigenous language of a curated list, established in a country where it is not official.
- A blocked language has a lesser status or a community in a country, such as Arabic in Israel. A country with a diaspora, such as Argentina for Welsh, blocks the language.
- No wrong option of a language question is a regional or blocked language of the target.
- A NOT language question asks about a fame tier 1 country with three official languages of distinct families. Its odd one out is no language the country holds with any status. Montenegro is never asked: its constitution makes Montenegrin, which the quiz has no German name for, the one official language, and the four it lists are only in official use.
- A regional-language question shows a regional language of the target; a target without one gets another type. No wrong option holds the language in any status.
- A currency option shows the unit name without the country, such as Peso or Dollar.
- No two options of a currency question share a currency family, such as Rupee and Rupiah.
- A currency prompt shows a unit name; a country pays with it when every currency it has carries that name. A country that holds such a currency beside another, or one of its family, is never an option.
- A NOT currency question asks only about a country whose continent has three countries paying with that unit, such as Denmark for the Euro.
- No two options of a language question share a language family, such as Hindi and Urdu.
- Neighbours share an undisputed land border, that is a land border both states agree on; a border a player could argue either way is never asked.
- A neighbour question needs one neighbour, a NOT neighbour question three. Its wrong options come first from the neighbours' neighbours, then the subregion, the continent and the rest of the pool, at every level.
- A neighbour whose name shares a word with the target's, such as Sudan and South Sudan, is never an option.
- A calling code is the ITU country code, such as +49; the NANP countries share +1.
- A calling code names a country only when exactly one country holds it and no country uses it in practice. So +1, +7 and the codes the excluded countries use never prompt for a capital or a neighbour.
- Calling-code questions ask only about fame tier 1 countries. VA, XK, PS and KZ have no calling code in the quiz: a player could argue theirs, so no calling-code question offers them, and a code they use never names a country.

## Runs

A run is one player's pass through freshly drawn questions. It starts with a name and lasts until the first miss.

- A name has 1 to 20 characters after trimming; inner spaces collapse to one.
- It holds letters, digits, spaces, `_`, `-` and `.`, with at least one letter or digit. It appears publicly on the leaderboards and need not be unique.
- The server serves one question at a time and starts its clock when it serves it.
- A question is drawn when the run first reaches its position, then stored with the run.
- A question shows 15 seconds. The server accepts an answer for 2 more seconds, the grace for slow networks.
- An answer within 300 ms of serving counts as wrong: no person reads that fast.
- A correct answer adds one point to the score. The next question follows.
- A reload shows the same open question; its clock keeps running.

A run ends with one of three end reasons:

| End reason | When |
| --- | --- |
| `wrong` | The player picks a wrong option, or answers within 300 ms |
| `timeout` | The clock runs out before an answer arrives |
| `completed` | Every country of the pool was a target, so no question is left |

After a `wrong` or `timeout` end, the result shows one learning card: the correct option beside the pick, one sentence and the target's facts. A completed run has none. A finished run never changes.

Under the learning card, a did-you-know card shows one shipped fact or one phrase set about the target, with its source.
A phrase set is up to five basic words in an official language of the target other than German and English.
When the target has both, each kind shows half the time. The run id picks the card, so the result does not change on reload. A completed run, or a target without shipped content, gets none.

## Sharing

A finished run with a score above 0 can be shared as a share link.

- A share link shows the name and score of an ended, visible run, and starts a fresh, independent run.
- A hidden, unknown or unfinished run's link names nobody; its page still starts a run.

## Leaderboard

One global leaderboard holds every visible ended run.

- It shows the top 100 players by their best ended run: by score descending, then by earlier end.
- Equal scores share a rank: 1, 1, 3.
- A finished run shows its player's global rank.
- A player appears once, with their best run; the name shown is that run's.
- A hidden run appears on no leaderboard. Only the owner hides runs, always every run of one player.
