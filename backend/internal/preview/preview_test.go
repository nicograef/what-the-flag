package preview

import (
	"fmt"
	"testing"
)

func TestLayout(t *testing.T) {
	canvas := Box{W: Width, H: Height}
	for _, lines := range []Lines{{1, 1}, {1, 2}, {2, 1}, {2, 2}} {
		t.Run(fmt.Sprintf("%d dare, %d target", lines.Dare, lines.Target), func(t *testing.T) {
			b := Layout(lines)
			if len(b.Dare) != lines.Dare || len(b.Target) != lines.Target {
				t.Fatalf("got %d dare and %d target boxes, want %d and %d", len(b.Dare), len(b.Target), lines.Dare, lines.Target)
			}
			column := append(append(append([]Box{b.Wordmark}, b.Dare...), b.Target...), b.Host)
			for _, box := range append(column, b.Medallion, b.Score, b.InARow) {
				if !inside(box, canvas) {
					t.Errorf("box %+v leaves the %d×%d canvas", box, Width, Height)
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
			for _, box := range []Box{b.Score, b.InARow} {
				if !inside(box, b.Medallion) {
					t.Errorf("box %+v leaves the medallion %+v", box, b.Medallion)
				}
			}
		})
	}
}

func inside(b, outer Box) bool {
	return b.X >= outer.X && b.Y >= outer.Y && b.X+b.W <= outer.X+outer.W && b.Y+b.H <= outer.Y+outer.H
}

func TestCovers(t *testing.T) {
	for name, want := range map[string]bool{"سارا": false, "李明": false, "Zoë": true, "Złoty": true} {
		if got := Covers(name); got != want {
			t.Errorf("Covers(%q) = %v, want %v", name, got, want)
		}
	}
}
