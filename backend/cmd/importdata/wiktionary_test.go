package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/nicograef/what-the-flag/internal/content"
	"github.com/nicograef/what-the-flag/internal/country"
)

// helloPage wraps translation rows, as Wiktionary renders them, in the hello entry's pinned table.
func helloPage(rows string) map[string][]byte {
	return map[string][]byte{"hello": []byte(`<div class="NavFrame"><div class="NavContent">` +
		`<table class="translations" data-gloss="greeting"><tbody><tr><td><ul>` + rows + `</ul></td></tr></tbody></table></div></div>`)}
}

func TestExtractPhrases(t *testing.T) {
	const (
		hungarian = `<li>Hungarian: <span class="Latn" lang="hu"><a href="/wiki/szia">szia</a></span>, ` +
			`<span class="Latn" lang="hu"><a href="/wiki/sziasztok">sziasztok</a></span></li>`
		russian = `<li>Russian: <span class="Cyrl" lang="ru"><a href="/wiki/привет" title="привет">приве́т</a></span>` +
			`<span class="tpos">&#160;<a href="https://ru.wiktionary.org/wiki/привет">(ru)</a></span> (<span lang="ru-Latn" class="tr Latn">privét</span>), ` +
			`<span class="Cyrl" lang="ru"><a href="/wiki/здорово">здоро́во</a></span> (<span lang="ru-Latn" class="tr Latn">zdoróvo</span>)</li>`
		serboCroatian = `<li>Serbo-Croatian:<dl><dd>Cyrillic: <span class="Cyrl" lang="sh"><a href="/wiki/здраво" title="здраво">здра̏во</a></span></dd>` +
			`<dd>Latin: <span class="Latn" lang="sh"><a href="/wiki/zdravo" title="zdravo">zdrȁvo</a></span></dd></dl></li>`
		// Fijian waits for checking, so it gives no term.
		unchecked = `<li>Fijian: <span class="ttbc"><sup class="ttbc">(please verify)</sup> <span class="Latn" lang="fj">bula</span></span></li>`
	)
	tests := []struct {
		name  string
		rows  string
		codes map[string]content.WiktionaryCode
		lang  string
		want  []country.Word
		// problem is a substring of a wanted problem; warning one of the warn line.
		problem string
		warning string
	}{
		{"first translation", hungarian, nil, "hu", []country.Word{{Key: "hello", Word: "szia"}}, "", ""},
		{"rendered transliteration", russian, nil, "ru", []country.Word{{Key: "hello", Word: "привет", Transliteration: "privét"}}, "", ""},
		{"title of an inflected form", `<li>Serbo-Croatian:<dl><dd>Cyrillic: <span class="Cyrl" lang="sh"><a href="/wiki/захваљивати" title="захваљивати">захваљујем</a></span></dd></dl></li>`,
			map[string]content.WiktionaryCode{"sr": {Code: "sh", Script: "Cyrl"}}, "sr", []country.Word{{Key: "hello", Word: "захваљујем"}}, "", ""},
		{"missing transliteration", serboCroatian, map[string]content.WiktionaryCode{"sr": {Code: "sh", Script: "Cyrl"}}, "sr",
			[]country.Word{{Key: "hello", Word: "здраво", Transliteration: "zdravo"}}, "", ""},
		{"unpaired transliteration", `<li>Serbo-Croatian:<dl><dd>Cyrillic: <span class="Cyrl" lang="sh">здра̏во</span>, <span class="Cyrl" lang="sh">ћа̑о</span></dd>` +
			`<dd>Latin: <span class="Latn" lang="sh">zdrȁvo</span></dd></dl></li>`,
			map[string]content.WiktionaryCode{"sr": {Code: "sh", Script: "Cyrl"}}, "sr", []country.Word{{Key: "hello", Word: "здра̏во"}}, "", ""},
		{"mapped code", serboCroatian, map[string]content.WiktionaryCode{"hr": {Code: "sh", Script: "Latn"}}, "hr",
			[]country.Word{{Key: "hello", Word: "zdravo"}}, "", ""},
		{"transliteration in another row", `<li>Hungarian: <span class="Latn" lang="hu">szia</span></li><li>Klingon: <span lang="tlh-Latn" class="tr Latn">nuqneH</span></li>`, nil, "hu",
			[]country.Word{{Key: "hello", Word: "szia"}}, "", ""},
		{"slash pair", `<li>Chinese:<dl><dd>Mandarin: <span class="Hant" lang="cmn">謝謝</span><span class="Zsym mention">&#160;/ </span>` +
			`<span class="Hans" lang="cmn">谢谢</span> (<span lang="cmn-Latn" class="tr Latn">xièxie</span>)</dd></dl></li>`,
			map[string]content.WiktionaryCode{"zh": {Code: "cmn", Script: "Hans"}}, "zh", []country.Word{{Key: "hello", Word: "谢谢", Transliteration: "xièxie"}}, "", ""},
		{"Hani for Hans", `<li>Chinese:<dl><dd>Mandarin: <span class="Hani" lang="cmn">你好</span> (<span lang="cmn-Latn" class="tr Latn">nǐ hǎo</span>)</dd></dl></li>`,
			map[string]content.WiktionaryCode{"zh": {Code: "cmn", Script: "Hans"}}, "zh", []country.Word{{Key: "hello", Word: "你好", Transliteration: "nǐ hǎo"}}, "", ""},
		{"term to be checked", hungarian + unchecked, nil, "fj", nil, "", "1 official languages have no Wiktionary row: fj"},
		{"wiktionary code maps to itself", hungarian, map[string]content.WiktionaryCode{"hu": {Code: "hu"}}, "hu",
			[]country.Word{{Key: "hello", Word: "szia"}}, "wiktionaryCodes maps hu to itself", ""},
		{"wiktionary code without a table", hungarian, map[string]content.WiktionaryCode{"zh": {Code: "cmn"}}, "zh",
			nil, "wiktionaryCodes maps zh to cmn, which no Wiktionary table holds", "1 official languages have no Wiktionary row: zh"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tables, err := extractPhrases(helloPage(tt.rows))
			if err != nil {
				t.Fatal(err)
			}
			if got := phraseWords(tables, wiktionaryCode(tt.codes, tt.lang)); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("words %+v, want %+v", got, tt.want)
			}
			warnings, problems := checkWiktionaryCodes(tt.codes, tables, []string{tt.lang})
			switch {
			case tt.problem == "" && len(problems) > 0:
				t.Errorf("problems %q, want none", problems)
			case tt.problem != "" && !strings.Contains(strings.Join(problems, "\n"), tt.problem):
				t.Errorf("problems %q lack %q", problems, tt.problem)
			}
			if got := strings.Join(warnings, "\n"); got != tt.warning {
				t.Errorf("warnings %q, want %q", got, tt.warning)
			}
		})
	}
}
