package day04

import "strings"

type Day struct{}

func minInstructions(barcode string) int {
	n := len(barcode)
	for k := 1; k <= n; k++ {
		if consistent(barcode, k) {
			return k
		}
	}
	return n
}

func consistent(barcode string, k int) bool {
	for residue := 0; residue < k; residue++ {
		color := byte(0)
		for i := residue; i < len(barcode); i += k {
			if barcode[i] == '?' {
				continue
			}
			if color == 0 {
				color = barcode[i]
			} else if barcode[i] != color {
				return false
			}
		}
	}
	return true
}

func (Day) Part1(input string) int {
	total := 0
	for _, barcode := range strings.Split(input, "\n") {
		total += minInstructions(barcode)
	}
	return total
}

func (Day) Part2(input string) int {
	barcode := strings.ReplaceAll(input, "\n", "")
	return minInstructions(barcode)
}
