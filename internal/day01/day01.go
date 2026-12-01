package day01

import (
	"sort"
	"strconv"
	"strings"
)

type Day struct{}

// Part1 multiplies the three most frequent numbers in the input.
func (Day) Part1(input string) int {
	return solve(input, true)
}

// Part2 multiplies the three least frequent numbers in the input.
func (Day) Part2(input string) int {
	return solve(input, false)
}

func solve(input string, mostFrequent bool) int {
	counts := make(map[int]int)
	for _, line := range strings.Split(input, "\n") {
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			continue
		}
		counts[n]++
	}

	type pair struct {
		key   int
		count int
	}
	pairs := make([]pair, 0, len(counts))
	for k, v := range counts {
		pairs = append(pairs, pair{key: k, count: v})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if mostFrequent {
			return pairs[i].count > pairs[j].count
		}
		return pairs[i].count < pairs[j].count
	})

	return pairs[0].key * pairs[1].key * pairs[2].key
}
