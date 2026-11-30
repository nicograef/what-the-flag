package preview

import (
	"fmt"
	"testing"
)

func TestLayout(t *testing.T) {
	canvas := box{W: width, H: height}
	for _, lines := range []lineCounts{{1, 1}, {1, 2}, {2, 1}, {2, 2}} {
		t.Run(fmt.Sprintf("%d dare, %d target", lines.Dare, lines.Target), func(t *testing.T) {
			b := layout(lines)
			if len(b.Dare) != lines.Dare || len(b.Target) != lines.Target {
				t.Fatalf("got %d dare and %d target boxes, want %d and %d", len(b.Dare), len(b.Target), lines.Dare, lines.Target)
			}
			column := append(append(append([]box{b.Wordmark}, b.Dare...), b.Target...), b.Host)
			for _, box := range append(column, b.Medallion, b.Score, b.InARow) {
				if !inside(box, canvas) {
					t.Errorf("box %+v leaves the %d×%d canvas", box, width, height)
				}
			}
			for i := 1; i < len(column); i++ {
				if column[i].Y < column[i-1].Y+column[i-1].H {
					t.Errorf("column box %+v overlaps the one above, %+v", column[i], column[i-1])
				}
			}
			for _, box := range column {
				if box.X < b.Medallion.X+b.Medallion.W {
					t.Errorf("column box %+v overlaps the medallion %+v", box, b.Medallion)
				}
			}
			for _, box := range []box{b.Score, b.InARow} {
				if !inside(box, b.Medallion) {
					t.Errorf("box %+v leaves the medallion %+v", box, b.Medallion)
				}
			}
		})
	}
}

func inside(b, outer box) bool {
	return b.X >= outer.X && b.Y >= outer.Y && b.X+b.W <= outer.X+outer.W && b.Y+b.H <= outer.Y+outer.H
}

func TestCovers(t *testing.T) {
	for name, want := range map[string]bool{"سارا": false, "李明": false, "Zoë": true, "Złoty": true} {
		if got := covers(name); got != want {
			t.Errorf("covers(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestStrings(t *testing.T) {
	for _, tt := range []struct {
		locale                                       Locale
		title, description, dare, nameless, row, alt string
	}{
		{
			German,
			"Mia fordert dich heraus: 7 in Folge", "Eigenes Spiel, gleiche Regeln. Schaffst du 8?",
			"Mia fordert dich heraus", "Du wirst herausgefordert", "in Folge", "Mia mit 7 in Folge bei What The Flag",
		},
		{
			English,
			"Mia challenges you: 7 in a row", "Your own game, same rules. Can you get 8?",
			"Mia challenges you", "You are challenged", "in a row", "Mia with 7 in a row on What The Flag",
		},
	} {
		s := textsFor(tt.locale)
		got := []string{s.Title("Mia", 7), s.Description(7), s.Dare("Mia"), s.DareNameless, s.InARow, s.Alt("Mia", 7)}
		want := []string{tt.title, tt.description, tt.dare, tt.nameless, tt.row, tt.alt}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s string %d = %q, want %q", tt.locale, i, got[i], want[i])
			}
		}
	}
}
