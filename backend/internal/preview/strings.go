package preview

import "fmt"

// Locale is the language a preview speaks.
type Locale string

// The preview's locales; German is the default.
const (
	German  Locale = "de"
	English Locale = "en"
)

// texts are a locale's preview strings. Title, Description and Alt take the sharer's score; Description names the target, one more than the score.
type texts struct {
	Title        func(name string, score int) string
	Description  func(score int) string
	Dare         func(name string) string
	DareNameless string
	InARow       string
	Alt          func(name string, score int) string
	OGLocale     string
}

var localeTexts = map[Locale]texts{
	German: {
		Title: func(name string, score int) string {
			return fmt.Sprintf("%s fordert dich heraus: %d in Folge", name, score)
		},
		Description:  func(score int) string { return fmt.Sprintf("Eigenes Spiel, gleiche Regeln. Schaffst du %d?", score+1) },
		Dare:         func(name string) string { return name + " fordert dich heraus" },
		DareNameless: "Du wirst herausgefordert",
		InARow:       "in Folge",
		Alt: func(name string, score int) string {
			return fmt.Sprintf("%s mit %d in Folge bei What The Flag", name, score)
		},
		OGLocale: "de_DE",
	},
	English: {
		Title:        func(name string, score int) string { return fmt.Sprintf("%s challenges you: %d in a row", name, score) },
		Description:  func(score int) string { return fmt.Sprintf("Your own game, same rules. Can you get %d?", score+1) },
		Dare:         func(name string) string { return name + " challenges you" },
		DareNameless: "You are challenged",
		InARow:       "in a row",
		Alt: func(name string, score int) string {
			return fmt.Sprintf("%s with %d in a row on What The Flag", name, score)
		},
		OGLocale: "en_US",
	},
}

// textsFor returns locale and its texts, or German and its texts for a locale without any.
func textsFor(locale Locale) (Locale, texts) {
	if t, ok := localeTexts[locale]; ok {
		return locale, t
	}
	return German, localeTexts[German]
}
