package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"

	"aoc2026/internal/days/day01"
	"aoc2026/internal/days/day02"
	"aoc2026/internal/days/day03"
	"aoc2026/internal/days/day04"
	"aoc2026/internal/days/day05"
	"aoc2026/internal/days/day06"
	"aoc2026/internal/days/day07"
	"aoc2026/internal/days/day08"
	"aoc2026/internal/days/day09"
	"aoc2026/internal/days/day10"
	"aoc2026/internal/days/day11"
	"aoc2026/internal/days/day12"
	"aoc2026/internal/input"
)

type Day interface {
	Part1(input string) int
	Part2(input string) int
}

var days = map[int]Day{
	1:  day01.Day{},
	2:  day02.Day{},
	3:  day03.Day{},
	4:  day04.Day{},
	5:  day05.Day{},
	6:  day06.Day{},
	7:  day07.Day{},
	8:  day08.Day{},
	9:  day09.Day{},
	10: day10.Day{},
	11: day11.Day{},
	12: day12.Day{},
}

func main() {
	if len(os.Args) < 2 {
		runAll()
		return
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

	runDay(n, d, data)
}

func runAll() {
	keys := make([]int, 0, len(days))
	for k := range days {
		keys = append(keys, k)
	}
	sort.Ints(keys)

	for _, n := range keys {
		d := days[n]
		data, err := input.Read(fmt.Sprintf("inputs/day%02d.txt", n))
		if err != nil {
			fmt.Printf("day %d: reading input: %v\n", n, err)
			continue
		}
		runDay(n, d, data)
	}
}

func runDay(n int, d Day, data string) {
	start := time.Now()
	part1 := d.Part1(data)
	part1SolveTime := time.Since(start)

	start = time.Now()
	part2 := d.Part2(data)
	part2SolveTime := time.Since(start)

	fmt.Printf("Day %d Part 1: %d (%s)\n", n, part1, part1SolveTime)
	fmt.Printf("Day %d Part 2: %d (%s)\n", n, part2, part2SolveTime)
}
