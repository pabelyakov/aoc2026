package day02

import (
	"testing"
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
	got1 := (Day{}).Part2("vrvbvg")
	want1 := 33
	if got1 != want1 {
		t.Fatalf("Part2 Case 1 = %d, want %d", got1, want1)
	}
	got2 := (Day{}).Part2("groovyyoyo")
	want2:= 55
	if got2 != want2 {
		t.Fatalf("Part2 Case 2 = %d, want %d", got2, want2)
	}
	got3 := (Day{}).Part2("roygbvroygbvroygbv")
	want3 := 103
	if got3 != want3 {
		t.Fatalf("Part2 Case 3 = %d, want %d", got3, want3)
	}
}
