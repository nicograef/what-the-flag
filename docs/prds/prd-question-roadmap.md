# PRD: Question roadmap

| Item | Ships | Data it needs |
| --- | --- | --- |
| Capital traps | A curated famous city of the target as a distractor on capital answers, from level 3 | `capital-traps.json`: one or two cities per country, with `source` and `reason` |
| Former names | `former_name_name`: "Welches Land hieß früher Ceylon?" | `former-names.json`: name, country, last year in use, `source` |
| Largest by area | "Which is largest?" | `area` on `Country`, from mledoze |
| New formats | Landlocked, borders-both, EU membership, driving side | Each attribute with its question type |

- A trap is never a correct answer, a pool country's primary capital or a seat of government such as La Paz. The importer checks it.
- A question shows at most one trap, stored as an option code such as `city:AU`.
- With traps, game-rules.md gains the capital rule: the city law names; with several, the executive's seat; never controlled, the seat of government.
- A NOT variant needs three true members for some targets, a verifiable list, and no plain opposite: NOT landlocked means "has a coast".
- A new type needs a migration of the `run_questions` type and prompt CHECKs, plus `questionTypes`, `typeKinds` and its `messages.ts` sentence.
- No attribute's truth may depend on recognition, such as UN membership.
