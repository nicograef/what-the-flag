# Game rules

What The Flag asks about the 197 countries of the quiz pool: the 193 UN members, Vatican City, Palestine, Kosovo and Taiwan.
The data comes from open sources, credited in [NOTICE](../NOTICE). Its names, capitals and flags imply no political position.
Terms are defined in [UBIQUITOUS_LANGUAGE.md](UBIQUITOUS_LANGUAGE.md).

## Questions

A question asks about one target country and shows four options; exactly one is correct.
A NOT question shows three options that hold the relation; the correct option is the one that does not. Its sentence and a NICHT/NOT pill on the prompt mark it.
It pairs a prompt attribute with an answer attribute. Each question type has a difficulty tier. Each subject has a rank: flag, name and continent 1, capital 2, neighbour 3, official language 4, currency 5, calling code 7, regional language 8. A type's tier is the higher rank of its two subjects, plus 2 for a chain, where neither side is the name, plus 1 for NOT:

| Tier | Question types (prompt → answer) |
| --- | --- |
| 1 | flag → name, name → flag, name → continent |
| 2 | name → capital, capital → name, continent → NOT name |
| 3 | name → neighbour, flag → continent |
| 4 | name → official language, name → NOT neighbour, capital → continent, flag → capital, capital → flag |
| 5 | name → currency, currency → name, name → NOT official language, capital → neighbour |
| 6 | currency → NOT name, flag → official language, capital → official language, capital → NOT neighbour |
| 7 | name → calling code, calling code → name, flag → currency, capital → currency |
| 8 | regional language → name |
| 9 | calling code → capital, calling code → neighbour |
| 10 | calling code → NOT neighbour |

A run climbs one level every five questions. The level stays on the server; the player never sees it.

| Level | Questions | Type tiers | Wrong options first from | NOT maximum in five |
| --- | --- | --- | --- | --- |
| 1 | 1–5 | 1 | the continent | 0 |
| 2 | 6–10 | 1–2 | the continent | 0 |
| 3 | 11–15 | 1–3 | the continent | 0 |
| 4 | 16–20 | 1–4 | the subregion | 0 |
| 5 | 21–25 | 1–5 | the subregion | 1 |
| 6 | 26–30 | 2–6 | the subregion | 1 |
| 7 | 31–35 | 3–7 | the subregion | 1 |
| 8 | 36–40 | 4–8 | the subregion | 1 |
| 9 | 41–45 | 5–9 | the subregion | 1 |
| 10 | 46+ | 4–10 | the subregion | 2 |

- A level up to 9 asks the five tiers ending at its number, cut off below tier 1, so a tier first appears at the level of its number. Level 10, which never ends, asks tiers 4 to 10. Chains and neighbours start at level 3, calling codes at level 7.
- The type is drawn from the window with weight 3 for a type of the level's own tier, 2 one tier away and 1 further; level 10, which never ends, weighs every window type 1. Then a target among the countries of the current cycle not yet asked that the type can ask about, each equally likely at every level. When none fits, the window goes.
- No question type comes twice in a row. No language or currency is the correct answer twice within eight consecutive questions.
- A question and the four before it hold at most the level's NOT maximum of NOT questions, and no NOT question follows another. These rules yield only when no other type or target fits.
- A run is endless and moves through the pool in cycles. No country is the target twice in one cycle. A cycle ends once every pool country was the target; the next starts with all countries open again, but never with the previous question's target. The rules above run on across a cycle's end.
- A NOT question draws its three options that hold the relation through the same groups, at random within a group.
- A continent NOT question asks about a continent the target lies in by no count, such as Japan and Africa.
- Wrong options are drawn group by group. At levels 1 to 3 the groups are the target's continent, then the rest of the pool. From level 4 they are the target's subregion, such as Western Europe or the Caribbean, the rest of the continent, then the rest of the pool.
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
- A NOT language question asks about a country with three official languages of distinct families. Its odd one out is no language the country holds with any status. Montenegro is never asked: its constitution makes Montenegrin, which the quiz has no German name for, the one official language, and the four it lists are only in official use.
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
- VA, XK, PS and KZ have no calling code in the quiz: a player could argue theirs, so no calling-code question offers them, and a code they use never names a country.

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

A run ends with one of two end reasons:

| End reason | When |
| --- | --- |
| `wrong` | The player picks a wrong option, or answers within 300 ms |
| `timeout` | The clock runs out before an answer arrives |

After the end, the result shows one learning card: the correct option beside the pick, one sentence and the target's facts. A finished run never changes.

Under the learning card, a did-you-know card shows one shipped fact or one phrase set about the target, with its source.
A phrase set is up to five basic words in an official or regional language of the target.
When the target has both, each kind shows half the time. The run id picks the card, so the result does not change on reload. A target without shipped content gets none.

## Sharing

A finished run with a score above 0 can be shared as a share link.

- A share link shows the name and score of an ended, visible run, and starts a fresh, independent run.
- A hidden, unknown or unfinished run's link names nobody; its page still starts a run.
- In chats, a share link of an ended, visible run previews the sharer's name, score and target.

## Leaderboard

One global leaderboard holds every visible ended run.

- It shows the top 100 players by their best ended run: by score descending, then by earlier end.
- Equal scores share a rank: 1, 1, 3.
- A finished run shows its player's global rank.
- A player appears once, with their best run; the name shown is that run's.
- A hidden run appears on no leaderboard. Only the owner hides runs, always every run of one player.
