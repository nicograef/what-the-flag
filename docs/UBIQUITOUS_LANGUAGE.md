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
| Look-alike pair | Two flags a player cannot tell apart; they never share a flag question. | similar flags, twin flags |
| Question type | A prompt attribute, an answer attribute, a polarity (positive or NOT), a difficulty tier and a fame cap, e.g. flag to capital. | mode, quiz mode |
| NOT question | A question whose correct option is the one that does not hold the relation; its type id contains `_not_`. | negative question, inverse question |
| Difficulty tier | How hard a question type is, from tier 1 up; a level asks the tiers of its type window. | level |
| Type window | The tiers a level asks: two below the level up to the level, extended one tier down until it holds four types. | tier range |
| Fame ceiling | The least famous fame tier a level allows for targets and first-group wrong options. | fame gate |
| Fame cap | The least famous fame tier a question type allows for its targets at any level. Code: `QuestionType.FameCap`. | fame limit |
| Candidate group | One set of possible wrong options, such as the famous countries of the target's continent; groups are drawn in order. | proximity level |
| Giveaway | A name-capital pair sharing a word, such as Guatemala and Guatemala-Stadt; name → capital and capital → name skip its country. In a neighbour question, a country sharing a name word with the target, such as South Sudan for Sudan, is never an option. | leak |
| Neighbour | A pool country sharing an undisputed land border with another. Code: `Country.Borders`, `AttrNeighbour`. | adjacent country |
| Blocked border | A land border a player could argue either way, such as Spain and the United Kingdom at Gibraltar; never asked in either direction. Code: `Country.BlockedBorders`. | disputed border |
| Two-hop neighbour | A neighbour of a country's neighbour that is not its own neighbour; the first distractor group of neighbour questions. | ring 2 |
| Fame tier | How well known a country is, from its German Wikipedia pageview rank in the quiz pool and adjusted by a curated list. | popularity |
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
| Quiz | A stored sequence of questions with a public id; every run on it gets the same questions. | game, set, challenge |
| Run | One visitor's pass through a quiz, until the first wrong or late answer; its id is private. | game, round, session, attempt |
| Creator | The run that created its quiz; only creators count on the global leaderboard. | owner, host |
| Challenge link | The public link `/q/<quizId>` that lets others play the same quiz. | invite, share URL |
| Player name | The free text a visitor enters to start a run; the leaderboards show it. | username, account, nickname |
| Player | A visitor recognised by a player key, without signup; runs belong to a player, and a later account would attach to one. | user, account, profile |
| Player key | The random key in the HttpOnly cookie `wtf_player` that identifies a player; the server stores only its hash. | session, token, user id |
| Answer | The option a visitor picked for one question of a run, or a timeout. | result, guess |
| Score | The number of correct answers of a run. | points, high score |
| End reason | Why a run ended: `wrong`, `timeout` or `completed`. | status, outcome |
| Global leaderboard | The top 100 players of all time, each with their best visible creator run. | ranking, high-score list |
| Quiz leaderboard | The top 100 players of one quiz, each with their best visible run on it. | challenge ranking |
| Hidden run | A run the owner removed from every leaderboard. | banned, deleted |
| Level | The difficulty step of a run position, 1 to 10: one per five questions, level 10 from question 46 on. It sets the question types and target fame a question can have; the server sends it with every question and the result. | stage, band, round; tier (a tier is a question type's difficulty) |
| Rank name | The neutral title of a level shown beside its number, from Neuling (1) to Legende (10). | level name, theme |
| Personal best | The highest score over a player's ended runs, kept on the server per player key and sent as `best`. | high score; record is fine in UI copy |
| Hold to answer | Committing an option by holding it 400 ms with a touch or pen; a mouse click or a key commits at once. | long press, confirm |
| Arming | The 400 ms after a question renders in which its options ignore presses. | cooldown, debounce |
| Result guard | The 1000 ms after a result renders in which its buttons ignore presses. | cooldown, debounce |
| Learning card | The one card on the result screen after a miss: the correct option beside the pick, one sentence and a row of the target's key facts. | fact card, tip, info box |
| Run strip | One square per answer of a run in blocks of five, shown on the result and in the share text. | emoji grid, history |

## Terms of follow-up PRDs

These terms belong to features not yet built. Each row moves into the table above when its PRD ships.

| Term | Definition | Avoid | PRD |
| --- | --- | --- | --- |
| Daily quiz | The one quiz of a Europe/Berlin calendar day, the same for everyone: an ordinary quiz plus a date, without a creator. | Tagesquiz (in English text), quiz of the day | [daily quiz](prds/prd-daily-quiz.md) |
| Daily try | The one run a player key may start on the daily quiz during its day, by either start route. | attempt; "daily run" for the try, as a daily run is any run on a daily quiz | [daily quiz](prds/prd-daily-quiz.md) |
| Daily leaderboard | The quiz leaderboard of today's daily quiz, shown in the "Heute" tab. | today board, daily ranking | [daily quiz](prds/prd-daily-quiz.md) |
| Challenge preview | The personal Open Graph tags and image of a challenge link, naming the creator and score once the creator run has ended and is visible. | OG card, share card, link card | [challenge preview](prds/prd-challenge-preview.md) |
| Static preview | The site's fixed Open Graph tags and `og.png`, used by every page and by a challenge link without a challenge preview. | default preview, fallback card | [challenge preview](prds/prd-challenge-preview.md) |
| Story image | A 1080×1920 PNG of a finished run that the browser draws for stories, showing score, level, run strip and challenge link but no player or question. | story card, share image, screenshot | [story share image](prds/prd-story-share-image.md) |
| Did-you-know card | The card under the learning card on a missed run's result, holding one did-you-know fact or one phrase set. | fun fact card, trivia card | [did you know](prds/prd-did-you-know.md) |
| Did-you-know fact | A shipped, sourced sentence about a country, derived, drafted or written, that names none of its learning-card values. | trivia; bare "fact", which is the learning card's `fact` | [did you know](prds/prd-did-you-know.md) |
| Phrase set | Up to five basic words (hello, thank you, goodbye, yes, no) in an official language of a country, with their source. | phrasebook, vocabulary | [did you know](prds/prd-did-you-know.md) |
| Memory hook | A short trick under the learning sentence for remembering one attribute of the missed question's target, keyed by target and attribute, drafted or written and judged by id. | mnemonic, tip, Eselsbrücke, versus hook | [memory hooks](prds/prd-memory-hooks.md) |
| Content item | One id'd fact, phrase set or memory hook, generated or written. | entry, record | [generated content](prds/prd-generated-content.md) |
| Derived item | A content item the importer computes from structured data through a fixed template, without a model. | template fact, computed fact | [generated content](prds/prd-generated-content.md) |
| Draft | A content item the draft tool writes with a Claude model from vendored statements, leads and catalogue values. | AI fact, LLM fact | [generated content](prds/prd-generated-content.md) |
| Written item | A content item a curator writes in a curated file under an id no generator holds. | manual item, custom fact | [generated content](prds/prd-generated-content.md) |
| Judgement | A curated entry that accepts, edits, rejects or writes a content item by id, stamped with its hash. | approval; override, which corrects a source | [generated content](prds/prd-generated-content.md) |
| Stale judgement | A judgement whose hash no longer matches its item; it fails the gate until re-judged. | outdated judgement | [generated content](prds/prd-generated-content.md) |
| Shipped item | An accepted, edited or written item; the only kind the catalogue carries. | published item, live item | [generated content](prds/prd-generated-content.md) |
| Anchor | The Wikidata entity or property a drafted fact rests on; the last part of its id. | key, topic | [generated content](prds/prd-generated-content.md) |
| Copy guard | The check that fails a text sharing 8 consecutive normalised words with its same-language source text. | plagiarism check | [generated content](prds/prd-generated-content.md) |
| Fact check | The check that a draft's refs exist in the vendored statements or the catalogue and each number in its text equals a cited value. | verification | [generated content](prds/prd-generated-content.md) |
| Card-value guard | The check that a shipped fact names none of its country's learning-card labels. | spoiler check | [generated content](prds/prd-generated-content.md) |
| Hook guard | The check that a shipped hook names no country or label but its target and the target's values of its attribute. | spoiler check | [generated content](prds/prd-generated-content.md) |
| Unverified draft | A stored draft whose fact check fails against the current vendored data after a refetch; it ships only as an edit. | blocked fact | [generated content](prds/prd-generated-content.md) |
| Paid batch | One draft-tool invocation with spend enabled, run after the owner approved its dry run. | job; run, which is a game term | [generated content](prds/prd-generated-content.md) |
| Shared quiz | A quiz with a visible creator run on which the player has a run and another player has an ended visible run; a daily quiz is never one. | challenge quiz, common quiz | [overtaken card](prds/prd-overtaken-card.md) |
| Overtake | Another player's best visible ended run on a shared quiz that scores above the player's best there and ended after the player's latest run on it ended. | beaten, passed | [overtaken card](prds/prd-overtaken-card.md) |
| Overtaken card | The returning home's card that names the newest overtake on the player's three latest shared quizzes and links to that quiz's challenge page. | challenge card, alert, notification | [overtaken card](prds/prd-overtaken-card.md) |
| Installed app | What The Flag launched from its home-screen icon, in its own window without the browser bar (`display: standalone`). | PWA, native app | [installable app](prds/prd-installable-app.md) |
| Offline shell | The cached `/` the service worker serves when a navigation's network fetch fails; it shows the error banner. | offline mode, offline game | [installable app](prds/prd-installable-app.md) |
| Install row | The returning home's last element, a hideable offer to install the app that never shows inside the installed app. | install banner, install button | [installable app](prds/prd-installable-app.md) |
| Stale page | A page whose controlling service worker a newer one replaced; it reloads on its next route change outside a run. | outdated client, old version | [installable app](prds/prd-installable-app.md) |
