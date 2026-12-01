package main

import (
	"fmt"
	"os"
	"strconv"

	"aoc2026/internal/day01"
	"aoc2026/internal/input"
)

type Day interface {
	Part1(input string) int
	Part2(input string) int
}

var days = map[int]Day{
	1: day01.Day{},
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run . <day>")
		os.Exit(1)
	}

	n, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Printf("invalid day: %q\n", os.Args[1])
		os.Exit(1)
	}

	d, ok := days[n]
	if !ok {
		fmt.Printf("day %d not implemented\n", n)
		os.Exit(1)
	}

	data, err := input.Read(fmt.Sprintf("inputs/day%02d.txt", n))
	if err != nil {
		fmt.Printf("reading input: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Day %d Part 1: %d\n", n, d.Part1(data))
	fmt.Printf("Day %d Part 2: %d\n", n, d.Part2(data))
}
