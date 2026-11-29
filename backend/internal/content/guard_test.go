package content

import (
	"slices"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

// testCatalogue holds DE and AT, which border each other, DE with the regional language hsb, DJ and ZA, whose names hold a card value,
// UZ, whose currency's de label "Sum" is an English word, and ST, whose capital carries diacritics.
func testCatalogue() *country.Catalogue {
	return country.NewCatalogue(country.Dataset{
		Countries: []country.Country{
			{Code: "AT", Name: country.Names{De: "Österreich", En: "Austria"}, Capital: country.Names{De: "Wien", En: "Vienna"},
				Region: "Europe", Languages: []string{"de"}, Currencies: []string{"EUR"}, CallingCode: "+43", Borders: []string{"DE"}},
			{Code: "DE", Name: country.Names{De: "Deutschland", En: "Germany"}, Capital: country.Names{De: "Berlin", En: "Berlin"},
				Region: "Europe", Languages: []string{"de"}, RegionalLanguages: []string{"hsb"}, Currencies: []string{"EUR"}, CallingCode: "+49",
				Borders: []string{"AT"}},
			{Code: "DJ", Name: country.Names{De: "Dschibuti", En: "Djibouti"}, Capital: country.Names{De: "Dschibuti", En: "Djibouti"},
				Region: "Africa", Languages: []string{"ar", "fr"}, Currencies: []string{"DJF"}, CallingCode: "+253"},
			{Code: "ZA", Name: country.Names{De: "Südafrika", En: "South Africa"}, Capital: country.Names{De: "Pretoria", En: "Pretoria"},
				Region: "Africa", Languages: []string{"af", "en"}, Currencies: []string{"ZAR"}, CallingCode: "+27"},
			{Code: "ST", Name: country.Names{De: "São Tomé und Príncipe", En: "São Tomé and Príncipe"}, Capital: country.Names{De: "São Tomé", En: "São Tomé"},
				Region: "Africa", Languages: []string{"pt"}, Currencies: []string{"STN"}, CallingCode: "+239"},
			{Code: "UZ", Name: country.Names{De: "Usbekistan", En: "Uzbekistan"}, Capital: country.Names{De: "Taschkent", En: "Tashkent"},
				Region: "Asia", Languages: []string{"uz"}, Currencies: []string{"UZS"}, CallingCode: "+998"},
		},
		Labels: country.Labels{
			Languages: map[string]country.LanguageLabel{
				"af":  {Names: country.Names{De: "Afrikaans", En: "Afrikaans"}},
				"ar":  {Names: country.Names{De: "Arabisch", En: "Arabic"}},
				"de":  {Names: country.Names{De: "Deutsch", En: "German"}},
				"en":  {Names: country.Names{De: "Englisch", En: "English"}},
				"fr":  {Names: country.Names{De: "Französisch", En: "French"}},
				"hsb": {Names: country.Names{De: "Obersorbisch", En: "Upper Sorbian"}},
				"ru":  {Names: country.Names{De: "Russisch", En: "Russian"}},
				"pt":  {Names: country.Names{De: "Portugiesisch", En: "Portuguese"}},
				"uz":  {Names: country.Names{De: "Usbekisch", En: "Uzbek"}},
			},
			Currencies: map[string]country.CurrencyLabel{
				"DJF": {Names: country.Names{De: "Franc", En: "Franc"}},
				"EUR": {Names: country.Names{De: "Euro", En: "Euro"}},
				"STN": {Names: country.Names{De: "Dobra", En: "Dobra"}},
				"UZS": {Names: country.Names{De: "Sum", En: "Som"}},
				"ZAR": {Names: country.Names{De: "Rand", En: "Rand"}},
			},
			Regions: map[string]country.Names{"Africa": {De: "Afrika", En: "Africa"}, "Asia": {De: "Asien", En: "Asia"}, "Europe": {De: "Europa", En: "Europe"}},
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
		{"diacritics folded", "ST", country.Names{De: "Sao Tome und Principe – ein Fakt.", En: "Sao Tome and Principe – its capital is Sao Tome."},
			[]string{`en names its capital "São Tomé"`}},
		{"each text matches its own language's labels", "UZ", country.Names{De: "Usbekistan – zahlt in Som.", En: "Uzbekistan – the sum of two rivers."}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := guard.Check(tt.text, pool(cat, tt.target)); !slices.Equal(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCopyGuard(t *testing.T) {
	leads := []Lead{
		{ID: "de:Q912", Lang: "de", Text: "Mali ist ein Binnenstaat in Westafrika und grenzt an sieben andere Staaten der Region."},
		{ID: "en:Q912", Lang: "en", Text: "Mali is a landlocked country in West Africa, the eighth-largest country in Africa."},
	}
	tests := []struct {
		name string
		text country.Names
		want []string
	}{
		{"8-word shared run fails", country.Names{De: "Mali – ein Binnenstaat in Westafrika und grenzt an sieben Staaten.", En: "Mali – a fact."},
			[]string{`de shares 8 consecutive words with lead de:Q912: "ein binnenstaat in westafrika und grenzt an sieben"`}},
		{"7-word shared run passes", country.Names{De: "Mali – ein Binnenstaat in Westafrika und grenzt an viele.", En: "Mali – a fact."}, nil},
		{"case and punctuation do not hide a run", country.Names{De: "Mali – ein Fakt.", En: "Mali – IS A LANDLOCKED COUNTRY, IN WEST-AFRICA... and big."},
			[]string{`en shares 8 consecutive words with lead en:Q912: "mali is a landlocked country in west africa"`}},
		{"other language's lead is not checked", country.Names{De: "Mali is a landlocked country in West Africa, the eighth.", En: "Mali – a fact."}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CopyGuard(tt.text, leads); !slices.Equal(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
