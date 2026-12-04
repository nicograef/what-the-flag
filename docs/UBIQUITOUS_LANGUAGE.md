# Ubiquitous Language

| Term                 | Meaning                                                                                                         | Avoid                      |
| -------------------- | --------------------------------------------------------------------------------------------------------------- | -------------------------- |
| Quiz pool            | The 197 countries questions are drawn from; the dataset holds exactly these.                                    | sovereign list             |
| Catalogue            | The embedded dataset of pool countries, looked up by ISO alpha-2 code.                                          | database, country list     |
| Continent            | Africa, Americas, Asia, Europe or Oceania; code and wire call it region (`Country.Region`, `name_region`).      | region, outside code       |
| Official language    | A national-level or de facto national language; code and wire call it language (`Country.Languages`).           | national language          |
| Regional language    | A curated regional, minority, creole or indigenous language established where it is not official.               | dialect, minority language |
| Spoken-in list       | A regional language's countries where it is established and not official (`spokenIn`).                          | heartland                  |
| Blocked language     | A language with a lesser status or a community in a country; never asked, never a wrong option.                 | excluded language          |
| Language family      | Varieties a player could take for one another, such as Hindi and Urdu.                                          | language group             |
| Currency family      | Units a player could confuse, such as Rupee and Rupiah, or every Dollar.                                        | currency group             |
| Primary capital      | The one capital a question about a country uses.                                                                | main city                  |
| Flag key             | The opaque flag file name that hides the country code.                                                          | flag id, flag code         |
| Look-alike pair      | Two flags a player cannot tell apart at card size.                                                              | similar flags              |
| Question type        | A prompt, an answer, a polarity and a tier, such as flag → capital.                                             | mode                       |
| Kind                 | What a prompt shows or an option holds, one glyph each (`Kind`, `typeKinds`).                                   | category, mode             |
| Ask                  | The answer kind's glyph and one word above the options, such as "Währung?".                                     | question line              |
| NOT question         | A question whose correct option does not hold the relation; its type id contains `_not_`.                       | negative question          |
| Difficulty tier      | A question type's difficulty, 1 to 10.                                                                          | level                      |
| Level                | A run position's difficulty step, one per five questions, 1 to 10; it picks the type window.                    | stage, round, tier         |
| Type window          | The tiers a level asks.                                                                                         | tier range                 |
| Candidate group      | One ordered set of possible wrong options, such as the target's subregion.                                      | proximity level            |
| Giveaway             | A name and capital sharing a word, or an option sharing a name word with the target.                            | leak                       |
| Neighbour            | A pool country sharing an agreed land border (`Country.Borders`).                                               | adjacent country           |
| Blocked border       | A land border a player could argue, never asked (`Country.BlockedBorders`).                                     | disputed border            |
| Two-hop neighbour    | A neighbour's neighbour that is not a neighbour itself.                                                         | ring 2                     |
| Target               | The country a question asks about.                                                                              | solution                   |
| Distractor           | A wrong option.                                                                                                 | decoy                      |
| Lure share           | The share of answers that picked a distractor among answers offering it; `make stats` lists it.                 | pick rate                  |
| Calling code         | The ITU country code, such as +49; German copy says "Landesvorwahl".                                            | phone code, Vorwahl        |
| Blocked calling code | A code an excluded country uses in practice, such as +39 for Vatican City.                                      | alias code                 |
| Referring prompt     | A prompt naming the target by flag, capital or calling code to ask a further fact.                              | chain, outside tier rules  |
| Value prompt         | A prompt showing a value whose answer is a country, such as a regional language.                                | reverse question           |
| Question space       | Every case the generator can produce from the catalogue: type, target and prompt.                               | question pool              |
| True set             | A case's options that answer it correctly.                                                                      | correct set                |
| Contested set        | A case's options a player could defend though not true; never an option.                                        | grey zone                  |
| Content item         | One id'd fact or phrase set, such as `fact.ML.landlocked` (`content.Item`).                                     | entry, record              |
| Derived item         | A content item the importer renders from structured data without a model.                                       | template fact              |
| Draft                | A content item the draft tool writes with a Claude model (`content.Draft`).                                     | AI fact, LLM fact          |
| Written item         | A content item a curator writes under an id no generator holds.                                                 | custom fact                |
| Judgement            | A curated entry that accepts, edits, rejects or writes an item, stamped with its hash.                          | approval, override         |
| Stale judgement      | A judgement whose hash does not match its item; it fails the gate.                                              | outdated judgement         |
| Shipped item         | An accepted, edited or written item; the only kind the catalogue carries.                                       | live item                  |
| Anchor               | The Wikidata entity or property a draft rests on, the last part of its id.                                      | topic                      |
| Unverified draft     | A draft whose fact check fails against the current vendored data; it ships only as an edit with its own source. | blocked fact               |
| Paid batch           | One `make content-draft SPEND=1` invocation.                                                                    | job, run                   |
| Run                  | One player's pass through freshly drawn questions until the first miss; its id is private.                      | game, round, session       |
| Cycle                | A stretch of a run in which each pool country is the target at most once.                                       | lap                        |
| Share id             | A run's public id, which a share link carries.                                                                  | public run id              |
| Share link           | The public link `/s/<shareId>`.                                                                                 | challenge link, invite     |
| Share page           | The page a share link opens: the sharer's name and score, then a fresh run.                                     | lobby                      |
| Story image          | The 1080×1920 PNG the browser draws of a finished run for stories.                                              | share image                |
| Link preview         | The 1200×630 image and metas a chat shows for a share link.                                                     | OG card                    |
| Player               | A browser recognised by its player key, without signup.                                                         | user, account              |
| Player key           | The random key in the HttpOnly cookie `wtf_player`; the server stores its hash.                                 | session, token             |
| Score                | A run's number of correct answers.                                                                              | points                     |
| Personal best        | A player's highest ended score, sent as `best`; UI copy may say record.                                         | high score                 |
| Hidden run           | A run the owner removed from the leaderboard and every share link.                                              | banned, deleted            |
| Hold to answer       | Committing an option by holding it 200 ms on touch or pen; a click or key commits at once.                      | long press                 |
| Arming               | The 400 ms after a question renders in which options ignore presses.                                            | cooldown                   |
| Result guard         | The 1000 ms after a result renders in which its buttons ignore presses.                                         | cooldown                   |
| Learning card        | The result's card after a miss: correct option, pick and the target's key facts.                                | fact card                  |
| Did-you-know card    | The card under the learning card: one fact or one phrase set.                                                   | trivia card                |
| Did-you-know fact    | A shipped, sourced sentence about a country naming none of its learning-card values.                            | trivia, bare "fact"        |
| Phrase set           | Up to five basic words in a country's official or regional language, with a source.                             | phrasebook                 |
| Installed app        | The game launched from its home-screen icon, without the browser bar.                                           | PWA, native app            |
| Install row          | Home's hideable install offer for a returning player.                                                           | install banner             |
| Offline shell        | The cached `/` the service worker serves when a navigation fails.                                               | offline mode               |
| Stale page           | A page whose service worker a newer one replaced; it reloads on its next route change outside a run.            | old version                |
