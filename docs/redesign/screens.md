# Screens

Every screen of the final design (A+). Each entry links the annotated screenshot, the clean screenshot and the prototype source.

- The numbered notes below are the spec. The callouts drawn into the annotated images come from `tools/annotations.json`.
- Where an image differs from a note or from [prd-redesign.md](../prds/prd-redesign.md), the note and the PRD win.
- Names, scores and ranks are sample data. Real share ids are UUIDs.
- Learning cards on the images show sample sentences. The app shows the template sentences of [copy.md](copy.md#learning-sentences).
- Images show a header per screen. The PRD's header table wins, and the data credit line closes every route except play.

Flows:

- **First run:** 01 → 03 → 04/05 → 06 or 07 → 08
- **Returning player:** 02 → 03 → …
- **Friend with a share link:** link → 10 → 03 → result
- **Edge cases:** 14 (reload), 15 (connection lost), 16 (every country done)

## 01 · Home, first visit

![01 · Home, first visit](screens/annotated/F-HomeFirst.png)

Clean: [screens/F-HomeFirst.png](screens/F-HomeFirst.png) · Prototype: [prototypes/F-HomeFirst.dc.html](prototypes/F-HomeFirst.dc.html)

Route /. Shown while `/api/me` has no `lastName`. The only job: get a name and start.

1. One headline. The flag collage is decoration (`aria-hidden`). At most 640 px of height the collage hides and the headline shrinks to 34 px, so the start button stays in view.
2. Three plain rules, not steps: time limit, harder every 5 questions, one miss ends the run.
3. Name field: label above, 56 px tall, maxlength 20, autocomplete nickname. The hint says the name is public.
4. HoldButton. On touch, hold 300 ms while the fill runs left to right; releasing early cancels. A click, Enter or Space starts at once.
5. On touch, one line connects the start hold to answering.

## 02 · Home, returning player

![02 · Home, returning player](screens/annotated/F-Home.png)

Clean: [screens/F-Home.png](screens/F-Home.png) · Prototype: [prototypes/F-Home.dc.html](prototypes/F-Home.dc.html)

Route /. Shown when `/api/me` has a `lastName`. Record first, then the ways in.

1. Personal best: `best` from `/api/me` as the hero number. Below it, as plain soft text, "Dein bester Platz: N weltweit" from `worldRank`, when set. No level is shown.
2. Primary action, a plain button (a mistaken start costs nothing). 72 px tall, in the thumb zone.
3. `lastName` is shown, not asked again. "Name ändern" swaps the line for the name field.
4. Install row: below the playing-as line, 44 px, a phone icon and a hide button. Absent in the installed app and on a first visit. Not in the image.
5. Error banner: while `/api/me` fails, only the danger banner with the generic error text and "Erneut versuchen" shows, in place of either layout. Not in the image.

## 03 · Question (playable)

![03 · Question (playable)](screens/annotated/F-Question.png)

Clean: [screens/F-Question.png](screens/F-Question.png) · Prototype: [prototypes/F-Question.dc.html](prototypes/F-Question.dc.html)

Route /play/:runId. The core screen. No site header. Play header: level and streak; then the timer; then the prompt; answers in the thumb zone. Playable in tools/preview.html.

1. "Level N · Rank" from the question's `level`, 1 to 10, with the rank names of copy.md. Five pips: done, current (45 %), open (outlined). At level 10 they keep counting blocks of five.
2. Streak pill with flame: the current score. "+1" pops on each correct answer.
3. Gap pill: "Rekord in N", "Rekord eingestellt", then "Neuer Rekord" in gold. N counts to beating `best`. A first run shows none.
4. Timer bar from the server deadline (existing Countdown logic). Gold, orange at 5 s, red at 3 s, plus the number.
5. Prompt: question text, then a flag (232×174) or a word (28–46 px, gold, at most two lines). A NOT question adds the NICHT pill.
6. AnswerOption: full width, at least 64 px, 12 px gap for text; 2×2 grid, at least 124 px for flags.
   At most 640 px of height the flag shrinks to 20 % of the height, text options to 52 px, flag options to 96 px and the gap to 8 px, so all four options fit on a 320×568 screen.
   On touch, hold 300 ms to answer; sliding off or releasing early cancels. A click, Enter or Space answers at once.
   Options are `aria-disabled` for the first 400 ms of each question (arming).
7. On touch, the hint line shows for the first three questions of a first run. While a press is held it reads "Festhalten …".

## 04 · Correct, record passed live

![04 · Correct, record passed live](screens/annotated/F-Correct.png)

Clean: [screens/F-Correct.png](screens/F-Correct.png) · Prototype: [prototypes/F-Correct.dc.html](prototypes/F-Correct.dc.html)

The reveal after a correct answer, in the moment the run passes the personal best. Normal correct reveals are the same without the toast and confetti.

1. The streak pill turns gold once the run passes the gap target.
2. Toast, title only, for two events only: passing the gap target, and a level above the last question's ("Level 6 erreicht: Abenteurer"). Level 10 is the last level toast. One toast shows at a time; passing the target outranks a level up. The reveal holds 1.1 s instead of 0.65 s when a toast shows. On short screens the question and prompt fade to 15 % under it.
3. Correct option green with a check icon; others fade to 35 %. Colour is never the only signal.
4. The timer bar dims while the next question loads.

## 05 · Wrong, the reveal

![05 · Wrong, the reveal](screens/annotated/F-Wrong.png)

Clean: [screens/F-Wrong.png](screens/F-Wrong.png) · Prototype: [prototypes/F-Wrong.dc.html](prototypes/F-Wrong.dc.html)

The 1.3 s reveal after a wrong answer, before the result screen. It only marks; the explanation waits for the result screen.

1. Short status in a red pill: "Leider falsch", or "Zeit abgelaufen" on a timeout. Like the toasts, it floats at the top of the prompt area, so the reveal moves nothing.
2. Correct option green with a check badge.
3. The player's pick red with a cross badge and a short shake (none with reduced motion).
4. The result follows on its own; "Gleich siehst du dein Ergebnis …" shows only while it loads slowly.

## 06 · Game over, near miss

![06 · Game over, near miss](screens/annotated/F-GameOver.png)

Clean: [screens/F-GameOver.png](screens/F-GameOver.png) · Prototype: [prototypes/F-GameOver.dc.html](prototypes/F-GameOver.dc.html)

Route /play/:runId when the run ended near the personal best. Order: head, score line, gap bar, learning card, did-you-know card, then the sticky action bar.

1. The head follows the PRD's result table. "So knapp!" needs a gap of at most 3, or at most 15 % of the best. A far miss reads "Vorbei!" or "Zeit abgelaufen".
2. The image shows a run strip, which the app does not build.
3. Gap bar: the questions to a new record. It shows only on a tie or a near miss.
4. Learning card, exactly one per run: the correct answer beside the pick, one template sentence and a fact row.
   The image shows a curated hook in place of the sentence. The learning card shows no hook; it shows the template sentence.
5. Did-you-know card, under the learning card: one shipped fact or phrase set about the missed question's country and a "Quelle: …" link to its source.
   The run id picks the fact, so a reload shows the same one. A target without shipped content shows no card.
6. After a near miss, Play again leads and Share follows. Both are guarded for 1 s, so a late tap from the last question does nothing.

## 06b · Game over, text question

![06b · Game over, text question](screens/annotated/F-GameOverPhrases.png)

Clean: [screens/F-GameOverPhrases.png](screens/F-GameOverPhrases.png) · Prototype: [prototypes/F-GameOverPhrases.dc.html](prototypes/F-GameOverPhrases.dc.html)

The same result screen after a text question.

1. Learning card for a text question: the correct option and the pick as chips. When one pool country holds the pick, the sentence names it: "Polen – Währung: Złoty."
2. Did-you-know card as a phrase card: "So spricht man in: Ungarn", then up to five words in the target's language, each over its meaning. Each word carries `lang` and `dir`; a transliteration sits under it, hidden from screen readers.
3. Under the tiles, the language line "Sprache: Ungarisch" and the "Quelle: …" link to the phrase set's source.

## 07 · Game over, new record

![07 · Game over, new record](screens/annotated/F-Record.png)

Clean: [screens/F-Record.png](screens/F-Record.png) · Prototype: [prototypes/F-Record.dc.html](prototypes/F-Record.dc.html)

The result screen when `best.isNew` holds. At this peak, Share leads.

1. Crown, gold headline and a soft glow. The line reads "vorher {old}" from `best.previous`, then the world rank. A first run reads "Dein erster Rekord!" without "vorher".
2. The same learning card as on the near-miss screen.
3. The same did-you-know card under the learning card, about the missed question's country.
4. Share leads at a peak (first record, record, all done). Play again leads otherwise.

## 08 · Share sheet

![08 · Share sheet](screens/annotated/F-Share.png)

Clean: [screens/F-Share.png](screens/F-Share.png) · Prototype: [prototypes/F-Share.dc.html](prototypes/F-Share.dc.html)

Opened from any share button. Shows what friends will receive, then hands off to the system share sheet or the clipboard.

1. Bottom sheet over the result: a native `<dialog>`. Close button 44 px; Escape and a backdrop tap close it; focus returns to the trigger.
2. Preview of the message as a chat bubble: the static `og.png`, then the share text. At most 640 px of height the image shrinks to 22 % of it, so the actions stay in view.
3. Share text: "Nico schafft 27 in Folge bei What The Flag. Und du?", then the share link `/s/<shareId>`. It spoils no question.
4. `navigator.share` where available (phones), else copy to the clipboard with a "Kopiert!" confirmation.
5. Story row below the text actions: a 72×128 thumbnail of the story image beside a save link, and a story share where the browser shares files. The image does not show this row.

## 10 · Share link opened

![10 · Share link opened](screens/annotated/F-SharePage.png)

Clean: [screens/F-SharePage.png](screens/F-SharePage.png) · Prototype: [prototypes/F-SharePage.dc.html](prototypes/F-SharePage.dc.html)

Route /s/:shareId. Who dares and with what score, then name and hold to accept a fresh run of one's own.

1. Who dares, the name in gold, from `GET /api/shares/{shareId}`. A link that names nobody shows home's headline instead, and the hold reads Starten.
2. The score in the medallion, then the dare: score + 1, at most 197.
3. HoldButton. A returning player sees `lastName` instead of the field, as on home. The start never waits for the share lookup.

## 13 · Leaderboard

![13 · Leaderboard](screens/annotated/F-Leaderboard.png)

Clean: [screens/F-Leaderboard.png](screens/F-Leaderboard.png) · Prototype: [prototypes/F-Leaderboard.dc.html](prototypes/F-Leaderboard.dc.html)

Route /leaderboard. One board: the global top 100, without tabs.

1. Podium for the top three (2-1-3 order) with fixed medal colours and inks.
2. Rows 50 px; one row per player, with their best run; ties share a rank.
3. The own row is highlighted in place inside the top 100. An own row outside it is pinned to the bottom from `/api/me` with a Play button.

## 14 · Reload mid-run

![14 · Reload mid-run](screens/annotated/F-Resume.png)

Clean: [screens/F-Resume.png](screens/F-Resume.png) · Prototype: [prototypes/F-Resume.dc.html](prototypes/F-Resume.dc.html)

A reload shows the same open question, and its clock keeps running (server rule). The screen says so.

1. Banner under the timer when the first data fetched after mount has `deadline − serverNow < limitMs`. The timer beside it shows the seconds. Hidden on normal question loads.
2. The timer starts where the server says it is. An expired open question loads as the timeout result instead.

## 15 · Connection lost while answering

![15 · Connection lost while answering](screens/annotated/F-Offline.png)

Clean: [screens/F-Offline.png](screens/F-Offline.png) · Prototype: [prototypes/F-Offline.dc.html](prototypes/F-Offline.dc.html)

The answer request failed with a network error. The pick is kept and retried; the UI never counts it as wrong before the server answers.

1. Alert banner under the timer with an immediate retry button; automatic retries run until the deadline plus the 2 s grace.
2. The held pick stays marked (gold outline, spinner) and all options are `aria-disabled`.
3. Honest about the clock: the timer keeps running undimmed, as the server keeps counting; the 2 s grace covers short drops only.

## 16 · All 197 countries done

![16 · All 197 countries done](screens/annotated/F-Completed.png)

Clean: [screens/F-Completed.png](screens/F-Completed.png) · Prototype: [prototypes/F-Completed.dc.html](prototypes/F-Completed.dc.html)

End reason `completed`: every country of the quiz pool was a target. Rare, so it gets the biggest celebration.

1. Headline and 197 in gold.
2. 197 gold squares, one per country.
3. Share leads.

## Explorations

The three variants that led to A+ (see [analysis.md](analysis.md#3-variants-explored)). Prototypes in `prototypes/explorations/`.

| A · Arcade | B · Atlas | C · Thumb |
| --- | --- | --- |
| ![A-Home](screens/explorations/A-Home.png) | ![B-Home](screens/explorations/B-Home.png) | ![C-Home](screens/explorations/C-Home.png) |
| ![A-Question](screens/explorations/A-Question.png) | ![B-Question](screens/explorations/B-Question.png) | ![C-Question](screens/explorations/C-Question.png) |
| ![A-Correct](screens/explorations/A-Correct.png) | ![B-Result](screens/explorations/B-Result.png) | ![C-Result](screens/explorations/C-Result.png) |
| ![A-GameOver](screens/explorations/A-GameOver.png) | ![B-Leaderboard](screens/explorations/B-Leaderboard.png) | ![C-Challenge](screens/explorations/C-Challenge.png) |
| ![A-Challenge](screens/explorations/A-Challenge.png) |  |  |
| ![A-Leaderboard](screens/explorations/A-Leaderboard.png) |  |  |
