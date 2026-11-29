# Ubiquitous Language

| Term | Definition | Avoid |
| --- | --- | --- |
| Country | One entry of the catalogue, identified by its ISO 3166-1 alpha-2 code. | nation, state |
| Catalogue | All countries loaded from the generated dataset, looked up by code. | country list, database |
| Quiz pool | The 197 countries that questions are drawn from; the generated dataset holds exactly these. | sovereign list |
| Attribute | One kind of fact about a country with labels in both languages, e.g. capital or currency. | property, field |
| Continent | One of Africa, Americas, Asia, Europe, Oceania; a country can count in more than one. Code and wire call it region: `AttrRegion`, `Country.Region`/`OtherRegions`, the type ids `name_region`, `flag_region`, `capital_region`. | region (outside code) |
| Subregion | A part of a continent from the mledoze source, such as Western Europe or the Caribbean; from level 4 wrong options come from the target's subregion first. Code: `Country.Subregion`. | area, zone |
| Official language | A language official at national level in a country, or its de facto national language where none is official; language questions ask for one. Code and wire call it language: `Country.Languages`, `name_language`. | national language |
| Regional language | A curated regional, minority, indigenous or creole language established in a country where it is not official; the regional-language question asks for a country of its spoken-in list. Code and wire: `Country.RegionalLanguages`, `regional_language_name`. | dialect, minority language |
| Spoken-in list | A regional language's countries where it is established and not official; the possible correct answers of its question. Code: `spokenIn` in `data/regional-languages.json`; the learning card's `result.fact.spokenIn` lists instead every country where the language is official or regional. | heartland |
| Blocked language | A language with a lesser status or a community in a country, such as Arabic in Israel or Welsh in Argentina; never asked about it and never a wrong option for it. Code: `Country.BlockedLanguages`. | excluded language |
| Language family | Standard varieties of one language a player could take for one another, such as Hindi and Urdu; no two options of a language question share one. | language group |
| Currency family | Currency units a player could mistake for one another, such as Rupee and Rupiah, or every Dollar; no two options of a currency question share one. | currency group |
| Primary capital | The one capital a question about a country uses. | main city |
| Flag key | The opaque file name of a flag, which hides the country code. | flag id, flag code |
| Look-alike pair | Two flags a player cannot tell apart at card size, also under red–green colour blindness; they never share a flag question. | similar flags, twin flags |
| Question type | A prompt attribute, an answer attribute, a polarity (positive or NOT) and a difficulty tier, e.g. flag to capital. | mode, quiz mode |
| Kind | What a prompt shows or an option holds: flag, country, capital, continent, currency, official language, calling code, neighbour, or a regional language as a prompt; one glyph each. Code: `Kind`, `typeKinds`. | mode, category |
| Ask | The answer kind's glyph and one word above the options, such as "Währung?"; a NOT question's ask adds a pill, such as "KEIN Nachbar?". It names the full question sentence for screen readers. | question line, mode label |
| NOT question | A question whose correct option is the one that does not hold the relation; its type id contains `_not_`. | negative question, inverse question |
| Difficulty tier | How hard a question type is, from tier 1 to 10: the higher subject rank of its prompt and answer, plus 2 for a chain and 1 for NOT; a level asks the tiers of its type window. | level |
| Type window | The tiers a level asks: the five ending at the level, cut off below tier 1; level 10 asks tiers 4 to 10; a type of the level's own tier is drawn most often. | tier range |
| Candidate group | One set of possible wrong options, such as the countries of the target's subregion; groups are drawn in order. | proximity level |
| Giveaway | A name-capital pair sharing a word, such as Guatemala and Guatemala-Stadt; name → capital and capital → name skip its country. In a neighbour question, a country sharing a name word with the target, such as South Sudan for Sudan, is never an option. | leak |
| Neighbour | A pool country sharing an undisputed land border with another. Code: `Country.Borders`, `AttrNeighbour`. | adjacent country |
| Blocked border | A land border a player could argue either way, such as Spain and the United Kingdom at Gibraltar; never asked in either direction. Code: `Country.BlockedBorders`. | disputed border |
| Two-hop neighbour | A neighbour of a country's neighbour that is not its own neighbour; the first distractor group of neighbour questions. | ring 2 |
| Question | A target country, a question type, four options and the correct option. | task, challenge |
| Option | One of the four selectable answers of a question. | choice, answer |
| Target | The country a question asks about. | solution |
| Distractor | A wrong option. | decoy |
| Lure share | The share of answers that picked a distractor among the answers to questions offering it, per question type and target; `make stats` lists it. | pick rate, trap rate |
| Calling code | A country's ITU country code, such as +49; German copy says "Landesvorwahl". Code: `Country.CallingCode`, `AttrCallingCode`. | phone code, Vorwahl |
| Blocked calling code | A code an excluded country uses in practice, such as +39 for Vatican City; it never refers to a country. Code: `Country.BlockedCallingCodes`. | alias code |
| Referring prompt | A prompt that names the target by flag, capital or calling code and asks a further fact about it, such as the capital of the country with +49. | chain |
| Value prompt | A prompt that shows an attribute value whose answer is a country, such as a regional language or a calling code. A question stores the code a value prompt or a calling-code referring prompt shows: `QuestionType.PromptStored()`. | reverse question |
| Question space | Every question the generator can produce from the catalogue: each type, target and prompt, one case each. | question pool |
| True set | The options of a case that answer it correctly: the target, its values, or every country a prompted regional language is spoken in. | correct set |
| Contested set | The options of a case a player could defend though they are not true, such as another continent of the target or a look-alike's value. | grey zone |
| Defensible set | The true set and the contested set together; no wrong option lies in it. | fair set |
| Review dump | A Markdown listing of one fixed-seed question per case of the question space, for editorial review: `make data-review`. | sample report |
| Content item | One id'd fact or phrase set, generated or written. A fact's id reads `fact.<CC>.<key>`, such as `fact.ML.landlocked`. Code: `content.Item`. | entry, record |
| Derived item | A content item the importer computes from structured data through a fixed template, without a model; `make data` writes derived items to `data/generated/`. | template fact, computed fact |
| Written item | A content item a curator writes in a curated file under an id no generator holds. | manual item, custom fact |
| Judgement | A curated entry that accepts, edits, rejects or writes a content item by id, stamped with its hash. Code: `content.Judgement`, in `data/facts.json`. | approval; override, which corrects a source |
| Stale judgement | A judgement whose hash no longer matches its item; it fails the gate until re-judged. | outdated judgement |
| Shipped item | An accepted, edited or written item; the only kind the catalogue carries. | published item, live item |
| Card-value guard | The check that a shipped fact names none of its country's learning-card labels. Code: `content.CardValueGuard`. | spoiler check |
| Draft | A content item the draft tool writes with a Claude model from vendored statements and leads. Code: `content.Draft`, in `data/drafted/facts.drafted.json`. | AI fact, LLM fact |
| Anchor | The Wikidata entity or property a drafted fact rests on; the last part of its id, such as `fact.ML.Q9427`. | key, topic |
| Copy guard | The check that fails a text sharing 8 consecutive normalised words with a same-language lead its country's draft call sends. Code: `content.CopyGuard`. | plagiarism check |
| Fact check | The check that a draft's refs exist in the vendored statements and each number in its text equals a cited value, a year a cited date's year. Code: `content.FactCheck`. | verification |
| Unverified draft | A stored draft whose fact check fails against the current vendored data after a refetch; it ships only as an edit with its own source. | blocked fact |
| Paid batch | One `make content-draft SPEND=1` invocation, run after the owner approved its dry run. | job; run, which is a game term |
| Run | One visitor's pass through freshly drawn questions, until the first wrong or late answer; its id is private. | game, round, session, attempt |
| Cycle | A stretch of a run in which each pool country is the target at most once; it ends once every pool country was a target. | lap, pass |
| Share id | A run's public id, which a share link carries instead of the private run id. | public run id, quiz id |
| Share link | The public link `/s/<shareId>` that a share sends. | challenge link, invite |
| Share page | The page a share link opens: the sharer's name and score, then a start of a fresh run. | challenge page, lobby |
| Story image | A 1080×1920 PNG of a finished run that the browser draws for stories: the player's name, the score, the dare and the share link, never a question. The link shrinks to a 24 px floor, then takes two lines. A share sends it with the share text where the browser shares files. | story card, share image, screenshot |
| Link preview | The 1200×630 image and page metas a chat shows for a share link: the sharer's name, score and target, never a question. | OG card, thumbnail |
| Player name | The free text a visitor enters to start a run; the leaderboards show it. | username, account, nickname |
| Player | A visitor recognised by a player key, without signup; runs belong to a player, and a later account would attach to one. | user, account, profile |
| Player key | The random key in the HttpOnly cookie `wtf_player` that identifies a player; the server stores only its hash. | session, token, user id |
| Answer | The option a visitor picked for one question of a run, or a timeout. | result, guess |
| Score | The number of correct answers of a run. | points, high score |
| End reason | Why a run ended: `wrong` or `timeout`. | status, outcome |
| Global leaderboard | The top 100 players of all time, each with their best visible ended run. | ranking, high-score list |
| Hidden run | A run the owner removed from every leaderboard and share link. | banned, deleted |
| Level | The difficulty step of a run position, 1 to 10: one per five questions, level 10 from question 46 on. It sets the question types a question can have; it stays on the server, and the UI never shows it. | stage, band, round; tier (a tier is a question type's difficulty) |
| Personal best | The highest score over a player's ended runs, kept on the server per player key and sent as `best`. | high score; record is fine in UI copy |
| Hold to answer | Committing an option by holding it 200 ms with a touch or pen; a mouse click or a key commits at once. | long press, confirm |
| Arming | The 400 ms after a question renders in which its options ignore presses. | cooldown, debounce |
| Result guard | The 1000 ms after a result renders in which its buttons ignore presses. | cooldown, debounce |
| Learning card | The one card on the result screen after a miss: the correct option and the pick, the target where the correct option is not the target, and the target's key facts behind their kind glyphs. | fact card, tip, info box |
| Did-you-know card | The card under the learning card on a missed run's result, holding one did-you-know fact or one phrase set. The run id picks it, so a reload shows the same card. | fun fact card, trivia card |
| Did-you-know fact | A shipped, sourced sentence about a country, derived, drafted or written, that names none of its learning-card values. | trivia; bare "fact", which is the learning card's `fact` |
| Phrase set | Up to five basic words (hello, thank you, goodbye, yes, no) in an official or regional language of a country, with their source. | phrasebook, vocabulary |
| Installed app | What The Flag launched from its home-screen icon, in its own window without the browser bar (`display: standalone`). | PWA, native app |
| Install row | The returning home's last element, a hideable offer to install the app that never shows inside the installed app. | install banner, install button |
| Offline shell | The cached `/` the service worker serves when a navigation's network fetch fails; it shows the error banner. | offline mode, offline game |
| Stale page | A page whose controlling service worker a newer one replaced; it reloads on its next route change outside a run. | outdated client, old version |
