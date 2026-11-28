package content

import (
	"slices"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

// testCatalogue holds DE and AT, which border each other, and DJ and ZA, whose names hold a card value.
func testCatalogue() *country.Catalogue {
	return country.NewCatalogue(country.Dataset{
		Countries: []country.Country{
			{Code: "AT", Name: country.Names{De: "Österreich", En: "Austria"}, Capital: country.Names{De: "Wien", En: "Vienna"},
				Region: "Europe", Languages: []string{"de"}, Currencies: []string{"EUR"}, CallingCode: "+43", Borders: []string{"DE"}},
			{Code: "DE", Name: country.Names{De: "Deutschland", En: "Germany"}, Capital: country.Names{De: "Berlin", En: "Berlin"},
				Region: "Europe", Languages: []string{"de"}, Currencies: []string{"EUR"}, CallingCode: "+49", Borders: []string{"AT"}},
			{Code: "DJ", Name: country.Names{De: "Dschibuti", En: "Djibouti"}, Capital: country.Names{De: "Dschibuti", En: "Djibouti"},
				Region: "Africa", Languages: []string{"ar", "fr"}, Currencies: []string{"DJF"}, CallingCode: "+253"},
			{Code: "ZA", Name: country.Names{De: "Südafrika", En: "South Africa"}, Capital: country.Names{De: "Pretoria", En: "Pretoria"},
				Region: "Africa", Languages: []string{"af", "en"}, Currencies: []string{"ZAR"}, CallingCode: "+27"},
		},
		Labels: country.Labels{
			Languages: map[string]country.LanguageLabel{
				"af": {Names: country.Names{De: "Afrikaans", En: "Afrikaans"}},
				"ar": {Names: country.Names{De: "Arabisch", En: "Arabic"}},
				"de": {Names: country.Names{De: "Deutsch", En: "German"}},
				"en": {Names: country.Names{De: "Englisch", En: "English"}},
				"fr": {Names: country.Names{De: "Französisch", En: "French"}},
			},
			Currencies: map[string]country.CurrencyLabel{
				"DJF": {Names: country.Names{De: "Franc", En: "Franc"}},
				"EUR": {Names: country.Names{De: "Euro", En: "Euro"}},
				"ZAR": {Names: country.Names{De: "Rand", En: "Rand"}},
			},
			Regions: map[string]country.Names{"Africa": {De: "Afrika", En: "Africa"}, "Europe": {De: "Europa", En: "Europe"}},
		},
	})
}

func pool(cat *country.Catalogue, code string) country.Country {
	p := cat.Pool()
	return p[slices.IndexFunc(p, func(c country.Country) bool { return c.Code == code })]
}

func TestCardValueGuard(t *testing.T) {
	cat := testCatalogue()
	guard := NewCardValueGuard(cat)
	tests := []struct {
		name   string
		target string
		text   country.Names
		want   []string
	}{
		{"capital", "DE", country.Names{De: "Deutschland – Berlin ist groß.", En: "Germany – a fact."},
			[]string{`de names its capital "Berlin"`}},
		{"Afrikas matches Afrika", "DJ", country.Names{De: "Dschibuti – liegt im Osten Afrikas.", En: "Djibouti – a fact."},
			[]string{`de names its continent "Afrika"`}},
		{"Europa does not match Euro", "AT", country.Names{De: "Österreich – mitten in Europa.", En: "Austria – a fact."},
			[]string{`de names its continent "Europa"`}},
		{"neighbour", "AT", country.Names{De: "Österreich – a fact.", En: "Austria – larger than Germany's half."},
			[]string{`en names its neighbour "Germany"`}},
		{"calling code", "DE", country.Names{De: "Deutschland – wählt +49.", En: "Germany – 49 times."},
			[]string{`de names its calling code "+49"`}},
		{"calling code beside a decimal", "DE", country.Names{De: "Deutschland – +49,5 Grad.", En: "Germany – +491 and +49.5 degrees."}, nil},
		{"own name holds capital", "DJ", country.Names{De: "Dschibuti – Fläche: eines der 5 kleinsten Länder.", En: "Djibouti – area: one of the 5 smallest."}, nil},
		{"own name holds continent", "ZA", country.Names{De: "Südafrika – ein Fakt.", En: "South Africa – calling code: shared with no one."}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := guard.Check(tt.text, pool(cat, tt.target)); !slices.Equal(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
