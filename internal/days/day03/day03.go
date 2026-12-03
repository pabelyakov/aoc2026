package day03

import "strings"

type Day struct{}

func (Day) Part1(input string) int {
	lines := strings.Split(input, "\n")
	rows := len(lines)

	trees := make([]map[int]bool, rows)
	for r, line := range lines {
		trees[r] = make(map[int]bool)
		for c, ch := range line {
			if ch == '#' {
				trees[r][c] = true
			}
		}
	}

	count := 0
	for r1 := 0; r1 < rows; r1++ {
		for r2 := r1 + 1; r2 < rows; r2++ {
			d := r2 - r1
			for c := range trees[r1] {
				if trees[r2][c] && trees[r1][c+d] && trees[r2][c+d] {
					count++
				}
			}
		}
	}
	return count
}

func (Day) Part2(input string) int {
	lines := strings.Split(input, "\n")

	type point struct{ r, c int }
	var points []point
	trees := make(map[point]bool)
	for r, line := range lines {
		for c, ch := range line {
			if ch == '#' {
				points = append(points, point{r, c})
				trees[point{r, c}] = true
			}
		}
	}

	count := 0
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			p1, p2 := points[i], points[j]
			dr, dc := p2.r-p1.r, p2.c-p1.c
			for _, w := range [2]point{{-dc, dr}, {dc, -dr}} {
				if trees[point{p1.r + w.r, p1.c + w.c}] && trees[point{p2.r + w.r, p2.c + w.c}] {
					count++
				}
			}
		}
	}
	return count / 4
}
