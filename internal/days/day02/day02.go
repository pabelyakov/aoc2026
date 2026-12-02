package day02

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


// roygbv - 11
func (Day) Part1(input string) int {
	roadLength := 0
	currentIndex := 0
	for _, nextRune := range input {
		nextIndex := road[nextRune];
		
		if (currentIndex == nextIndex) {
			roadLength+=6
		} else {
			roadLength += (nextIndex - currentIndex + 6) % 6
		}
		currentIndex = nextIndex
	}
	return roadLength
}

func (Day) Part2(input string) int {
	instructions := make(map[rune]int);
	roadLength := 0
	for _, instruction := range input {
		instructions[instruction]++
	}
	


	return 2
}
