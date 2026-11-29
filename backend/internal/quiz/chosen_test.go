package quiz

import "testing"

func TestChosenCountry(t *testing.T) {
	// BB and DD share the continent R2; every currency belongs to one country.
	pool := fivePool("R1", "R2", "R3", "R2", "R5")
	question := func(id string, options ...string) Question {
		return Question{Type: typeOf(t, id), Target: "AA", Options: [4]string(options)}
	}
	tests := []struct {
		name   string
		q      Question
		chosen *int
		want   string
	}{
		{"country answer", question("flag_name", "AA", "BB", "CC", "DD"), new(2), "CC"},
		{"value one pool country holds", question("name_currency", "cAA", "cBB", "cCC", "cDD"), new(1), "BB"},
		{"value several pool countries hold", question("name_region", "R1", "R2", "R3", "R5"), new(1), ""},
		{"timeout", question("flag_name", "AA", "BB", "CC", "DD"), nil, ""},
		{"too-fast pick of the correct option", question("flag_name", "AA", "BB", "CC", "DD"), new(0), ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			if c := ChosenCountry(pool, tt.q, tt.chosen); c != nil {
				got = c.Code
			}
			if got != tt.want {
				t.Fatalf("ChosenCountry = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCorrectCountry(t *testing.T) {
	pool := fivePool("R1", "R2", "R3", "R2", "R5")
	question := func(id string, correct int, options ...string) Question {
		return Question{Type: typeOf(t, id), Target: "AA", Options: [4]string(options), Correct: correct}
	}
	for _, tt := range []struct {
		name string
		q    Question
		want string
	}{
		{"neighbour answer", question("name_neighbour", 1, "CC", "BB", "DD", "EE"), "BB"},
		{"NOT neighbour answer", question("name_not_neighbour", 3, "BB", "CC", "DD", "EE"), "EE"},
		{"target answer", question("flag_name", 0, "AA", "BB", "CC", "DD"), ""},
		{"value answer", question("name_currency", 0, "cAA", "cBB", "cCC", "cDD"), ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			if c := CorrectCountry(pool, tt.q); c != nil {
				got = c.Code
			}
			if got != tt.want {
				t.Fatalf("CorrectCountry = %q, want %q", got, tt.want)
			}
		})
	}
}
