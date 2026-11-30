package content

import (
	"slices"
	"testing"

	"github.com/nicograef/what-the-flag/internal/country"
)

func TestFactCheck(t *testing.T) {
	elevation := Ref{"Q1454300", PropElevation, "1153.0"}
	heritage := Ref{"Q9427", PropHeritage, WorldHeritageSite}
	statements := []Statement{{Ref: elevation}, {Ref: heritage}, {Ref: Ref{"Q912", PropHighestPoint, "Q1454300"}}}
	tests := []struct {
		name string
		text country.Names
		refs []Ref
		want []string
	}{
		{"value rounded to the shown precision passes", country.Names{De: "Mali – der Hombori Tondo ist rund 1.150 m hoch.", En: "Mali – Mount Hombori rises 1,153 m."},
			[]Ref{elevation}, nil},
		{"mismatched number fails", country.Names{De: "Mali – der Hombori Tondo ist 1.250 m hoch.", En: "Mali – Mount Hombori rises 1,153 m."},
			[]Ref{elevation}, []string{`de "1.250" equals no cited value`}},
		{"unknown ref fails", country.Names{De: "Mali – ein Fakt.", En: "Mali – a fact."},
			[]Ref{{"Q912", PropHighestPoint, "Q42"}}, []string{"ref Q912 P610 Q42 is no vendored statement"}},
		{"no ref fails", country.Names{De: "Mali – ein Fakt.", En: "Mali – a fact."}, nil, []string{"cites no statement"}},
		{"year fails", country.Names{De: "Mali – Timbuktu ist seit 1988 Welterbe.", En: "Mali – Timbuktu is a World Heritage Site."},
			[]Ref{heritage}, []string{`de "1988" equals no cited value`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FactCheck(tt.text, tt.refs, statements); !slices.Equal(got, tt.want) {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
