package day04

import "testing"

func TestMinInstructionsExamples(t *testing.T) {
	examples := []struct {
		barcode string
		want    int
	}{
		{"rgbrgbrgbr", 3},
		{"?rv", 2},
		{"o??v???y", 5},
		{"??bg?v??", 4},
		{"??b?????", 1},
		{"???", 1},
	}
	for _, e := range examples {
		if got := minInstructions(e.barcode); got != e.want {
			t.Errorf("minInstructions(%q) = %d, want %d", e.barcode, got, e.want)
		}
	}
}

func TestMinInstructionsEdgeCases(t *testing.T) {
	examples := []struct {
		name    string
		barcode string
		want    int
	}{
		{"single color", "r", 1},
		{"uniform", "vvvvvv", 1},
		{"alternating", "rgrgrg", 2},
		{"all unknown", "??????", 1},
		{"unknowns collapse to one color", "r??r??r?", 1},
		{"unknowns hide period two", "rg??rg", 2},
		{"conflict inside residue class", "?r?g", 3},
		{"no period shorter than length", "rgbg", 4},
		{"cut off mid period", "rgbrgbrg", 3},
	}
	for _, e := range examples {
		if got := minInstructions(e.barcode); got != e.want {
			t.Errorf("%s: minInstructions(%q) = %d, want %d", e.name, e.barcode, got, e.want)
		}
	}
}

func TestPart1(t *testing.T) {
	input := "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???"
	if got := (Day{}).Part1(input); got != 16 {
		t.Errorf("Part1 = %d, want 16", got)
	}
}

func TestPart2(t *testing.T) {
	input := "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n?y??v?or\n????r?o\n??\n?????\n?r??v?r"
	if got := (Day{}).Part2(input); got != 16 {
		t.Errorf("Part2 = %d, want 16", got)
	}
}

func TestPart2JoinsLines(t *testing.T) {
	input := "rg\nbr\ngb"
	if got := (Day{}).Part1(input); got != 6 {
		t.Errorf("Part1 = %d, want 6", got)
	}
	if got := (Day{}).Part2(input); got != 3 {
		t.Errorf("Part2 = %d, want 3", got)
	}
}
