package preview

import (
	"bytes"
	"fmt"
	"html/template"
)

// page is the preview page a crawler gets for a share link. html/template escapes every field.
var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="{{.Lang}}">
<head>
<meta charset="utf-8">
<meta name="robots" content="noindex">
<title>{{.Title}}</title>
<meta name="description" content="{{.Description}}">
{{with .URL}}<link rel="canonical" href="{{.}}">
<meta property="og:url" content="{{.}}">
{{end}}<meta property="og:type" content="website">
<meta property="og:site_name" content="` + brand + `">
<meta property="og:title" content="{{.Title}}">
<meta property="og:description" content="{{.Description}}">
{{with .OGLocale}}<meta property="og:locale" content="{{.}}">
{{end}}<meta property="og:image" content="{{.Image}}">
<meta property="og:image:type" content="image/png">
<meta property="og:image:width" content="{{.Width}}">
<meta property="og:image:height" content="{{.Height}}">
<meta property="og:image:alt" content="{{.Alt}}">
<meta name="twitter:card" content="summary_large_image">
<meta name="twitter:title" content="{{.Title}}">
<meta name="twitter:description" content="{{.Description}}">
<meta name="twitter:image" content="{{.Image}}">
</head>
<body>
<h1>{{.Title}}</h1>
<p><a href="{{.Link}}">{{.Link}}</a></p>
</body>
</html>
`))

type pageData struct {
	Lang, OGLocale          string
	Title, Description, Alt string
	URL, Link, Image        string
	Width, Height           int
}

// ogLocales maps a preview locale to its og:locale.
var ogLocales = map[Locale]string{German: "de_DE", English: "en_US"}

// generic is the page for a share link without a visible finished run: the site's fixed metas from
// frontend/index.html and the static og.png.
var generic = mustExecute(pageData{
	Lang:        "de",
	Title:       brand,
	Description: "Flags, countries and capitals: how many questions can you answer in a row?",
	Alt:         "What The Flag: a gold flag beside the name on a navy background",
	Link:        "https://what-the-flag.de/",
	Image:       "https://what-the-flag.de/og.png",
	Width:       1200,
	Height:      630,
})

// Page renders the preview page of card in locale. shareURL is the share link and imageURL the preview
// image's absolute URL; both must be absolute https URLs.
func Page(card Card, locale Locale, shareURL, imageURL string) ([]byte, error) {
	t := textsFor(locale)
	if _, ok := ogLocales[locale]; !ok {
		locale = German
	}
	return execute(pageData{
		Lang:        string(locale),
		OGLocale:    ogLocales[locale],
		Title:       t.Title(card.Name, card.Score),
		Description: t.Description(card.Score),
		Alt:         t.Alt(card.Name, card.Score),
		URL:         shareURL,
		Link:        shareURL,
		Image:       imageURL,
		Width:       width,
		Height:      height,
	})
}

// GenericPage returns the page for a share link that names no visible finished run.
func GenericPage() []byte { return generic }

func execute(d pageData) ([]byte, error) {
	var buf bytes.Buffer
	if err := page.Execute(&buf, d); err != nil {
		return nil, fmt.Errorf("render preview page: %w", err)
	}
	return buf.Bytes(), nil
}

func mustExecute(d pageData) []byte {
	b, err := execute(d)
	if err != nil {
		panic(err)
	}
	return b
}
