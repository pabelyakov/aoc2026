package day02

import (
	"testing"

	"aoc2026/internal/input"
)

func TestPart1(t *testing.T) {
	got1 := (Day{}).Part1("roygbv")
	want1 := 11
	if got1 != want1 {
		t.Fatalf("Part1 Case 1 = %d, want %d", got1, want1)
	}
	got2 := (Day{}).Part1("vbgyor")
	want2:= 30
	if got2 != want2 {
		t.Fatalf("Part1 Case 2 = %d, want %d", got2, want2)
	}
	got3 := (Day{}).Part1("vvvvvv")
	want3 := 35
	if got3 != want3 {
		t.Fatalf("Part1 Case 3 = %d, want %d", got3, want3)
	}
}

func TestPart2(t *testing.T) {
	data, err := input.Read("testdata/input.txt")
	if err != nil {
		t.Fatal(err)
	}

	got := (Day{}).Part2(data)
	want := 2
	if got != want {
		t.Fatalf("Part2 = %d, want %d", got, want)
	}
}
