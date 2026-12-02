package day02

type Day struct{}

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
	for _, nextRune := range input {
		nextIndex := road[nextRune];
		
		roadLength += calcLength(currentIndex, nextIndex)
		currentIndex = nextIndex
	}
	return roadLength
}

func (Day) Part2(input string) int {
	
	instructions := make(map[rune]int);

	for _, instruction := range input {
		instructions[instruction]++
	}

	roadLength := 0
	currentIndex := 0

	for instructionsCount(instructions) > 0 {
		maxLength := 0
		maxInstruction := 'r'
		for instruction, instructionCount := range(instructions) {
			if instructionCount <= 0 {
				continue
			}
			lenght := calcLength(currentIndex, road[instruction])
			if lenght > maxLength {
				maxLength = lenght
				maxInstruction = instruction
			}
		}
		roadLength += maxLength
		currentIndex = road[maxInstruction]
		instructions[maxInstruction]--
		maxLength = 0
	}
	
	
	return roadLength
}

func calcLength(currentIndex int, nextIndex int) int {
	if (currentIndex == nextIndex) {
			return 6
		} else {
			return (nextIndex - currentIndex + 6) % 6
		}
}

func instructionsCount(instructions map[rune]int) int {
	instructionsSum := 0
	for _, instructionCount := range instructions {
		instructionsSum += instructionCount
	}
	return instructionsSum
}
