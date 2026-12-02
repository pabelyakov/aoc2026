package day02

import (
	"fmt"
)

type Day struct{}

// r 
// o
// y
// g
// b
// v

var road = map[rune]int{
    'r': 0,
    'o': 1,
    'y': 2,
    'g': 3,
    'b': 4,
    'v': 5,
};


func (Day) Part1(input string) int {
	roadLength := 0
	currentIndex := 0
	for i, nextRune := range input {
    	fmt.Printf("байт %d: символ %c\n", i, nextRune)
		nextIndex := road[nextRune];
		if (currentIndex == nextIndex) {
			roadLength+=6
			continue
		} else if (nextIndex < currentIndex) {
			roadLength+=6
		}
		lenght := nextIndex - currentIndex
		if (lenght < 0) {
			lenght = - lenght
		}
		roadLength += lenght
		currentIndex = nextIndex
	}
	return roadLength
}

func (Day) Part2(input string) int {
	return 2
}
