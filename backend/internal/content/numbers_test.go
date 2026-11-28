package content

import (
	"slices"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

func TestNumberCheck(t *testing.T) {
	basis := map[string]string{"area": "83871", "germanyArea": "357114", "ratio": "4.257913", "band": "5", "count": "24", "ratioGD": "1038.2"}
	tests := []struct {
		name string
		text country.Names
		want []string
	}{
		{"value at the shown precision", country.Names{De: "Österreich – Deutschland ist etwa 4,3-mal so groß.", En: "Austria – Germany is about 4.3 times its size."}, nil},
		{"rounded thousands", country.Names{De: "Österreich – Fläche: 84.000 km².", En: "Austria – area: 84,000 km²; one of 5."}, nil},
		{"one thousand to two digits", country.Names{De: "Grenada – etwa 1.000-mal.", En: "Grenada – about 1,000 times."}, nil},
		{"old value", country.Names{De: "Österreich – Deutschland ist etwa 4,1-mal so groß.", En: "Austria – Germany is about 4.3 times its size."},
			[]string{`de "4,1" equals no basis value`}},
		{"one significant digit", country.Names{De: "Dschibuti – gilt in 20 Ländern.", En: "Djibouti – used in 24 countries."},
			[]string{`de "20" equals no basis value`}},
		{"over-precise value", country.Names{De: "Österreich – Deutschland ist etwa 4,26-mal so groß.", En: "Austria – Germany is about 4.25 times its size."},
			[]string{`en "4.25" equals no basis value`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NumberCheck(tt.text, basis); !slices.Equal(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
