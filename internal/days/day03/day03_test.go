package day03

import "testing"

func TestPart1Examples(t *testing.T) {
	oneSquare := []string{
		"#...#\n.....\n.....\n.....\n#...#",
		".#..#\n.....\n.....\n.#..#\n.....",
		".....\n.....\n.##..\n.##..\n.....",
		"#.###\n.##.#\n##.##\n.#.#.\n.##.#",
	}
	for i, in := range oneSquare {
		if got := (Day{}).Part1(in); got != 1 {
			t.Errorf("oneSquare[%d] = %d, want 1", i, got)
		}
	}

	twoSquares := []string{
		"#..#\n.##.\n.##.\n#..#",
		"#...#\n.....\n..#.#\n.....\n#.#.#",
		"#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#",
		".##..\n.##.#\n.....\n#.##.\n..##.",
	}
	for i, in := range twoSquares {
		if got := (Day{}).Part1(in); got != 2 {
			t.Errorf("twoSquares[%d] = %d, want 2", i, got)
		}
	}

	five := "#.#.#\n.....\n#.#.#\n.....\n#.#.#"
	if got := (Day{}).Part1(five); got != 5 {
		t.Errorf("five = %d, want 5", got)
	}

	thirty := "#####\n#####\n#####\n#####\n#####"
	if got := (Day{}).Part1(thirty); got != 30 {
		t.Errorf("thirty = %d, want 30", got)
	}
}

func TestPart2Examples(t *testing.T) {
	oneSquare := []string{
		"#...#\n.....\n.....\n.....\n#...#",
		".#...\n....#\n.....\n#....\n...#.",
		"..#..\n.....\n#...#\n.....\n..#..",
		"....#..\n.......\n#......\n.......\n......#\n.......\n..#....",
	}
	for i, in := range oneSquare {
		if got := (Day{}).Part2(in); got != 1 {
			t.Errorf("oneSquare[%d] = %d, want 1", i, got)
		}
	}

	sixSquares := []string{
		"#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#",
		"..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..",
	}
	for i, in := range sixSquares {
		if got := (Day{}).Part2(in); got != 6 {
			t.Errorf("sixSquares[%d] = %d, want 6", i, got)
		}
	}

	five := "#.###\n.##.#\n##.##\n.#.#.\n.##.#"
	if got := (Day{}).Part2(five); got != 5 {
		t.Errorf("five = %d, want 5", got)
	}

	row := "#######\n"
	all := row + row + row + row + row + row + "#######"
	if got := (Day{}).Part2(all); got != 196 {
		t.Errorf("all = %d, want 196", got)
	}
}
