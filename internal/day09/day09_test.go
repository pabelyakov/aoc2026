package day09

import (
	"testing"

	"aoc2026/internal/input"
)

func TestPart1(t *testing.T) {
	data, err := input.Read("testdata/input.txt")
	if err != nil {
		t.Fatal(err)
	}

	if got := (Day{}).Part1(data); got != 0 {
		t.Fatalf("Part1 = %d, want %d", got, 0)
	}
}

func TestPart2(t *testing.T) {
	data, err := input.Read("testdata/input.txt")
	if err != nil {
		t.Fatal(err)
	}

	if got := (Day{}).Part2(data); got != 0 {
		t.Fatalf("Part2 = %d, want %d", got, 0)
	}
}
