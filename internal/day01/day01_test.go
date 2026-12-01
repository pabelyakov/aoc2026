package day01

import (
	"testing"

	"aoc2026/internal/input"
)

func TestPart1(t *testing.T) {
	data, err := input.Read("testdata/input.txt")
	if err != nil {
		t.Fatal(err)
	}

	got := (Day{}).Part1(data)
	want := 186276
	if got != want {
		t.Fatalf("Part1 = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	data, err := input.Read("testdata/input.txt")
	if err != nil {
		t.Fatal(err)
	}

	got := (Day{}).Part2(data)
	want := 193050
	if got != want {
		t.Fatalf("Part2 = %d, want %d", got, want)
	}
}
