package main

import (
	"fmt"
	"strconv"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {

	banks := helpers.ReadFileReturnLines("data.txt")
	sum := 0
	for _, powerbank := range banks {
		sum += part2(powerbank)

	}
	println("Sum:", sum)
}

func part1(powerbank string) int {
	batteries := helpers.StringLineToNumberArray(powerbank, "")
	highestJoltage := 0
	highestSecondJoltage := 0
	startIndex := 0
	for i := range batteries {
		if batteries[i] > highestJoltage && i != len(batteries)-1 {
			highestJoltage = batteries[i]
			startIndex = i + 1
		}
	}
	for j := startIndex; j < len(batteries); j++ {
		if batteries[j] > highestSecondJoltage {
			highestSecondJoltage = batteries[j]
		}
	}
	stringNumber := strconv.Itoa(highestJoltage) + strconv.Itoa(highestSecondJoltage)
	number, _ := strconv.Atoi(stringNumber)
	fmt.Println("Found one:", powerbank, "with part:", stringNumber, " and  startindex:", startIndex)
	return number
}

func part2(powerbank string) int {
	batteries := helpers.StringLineToNumberArray(powerbank, "")
	remainingbatteries := 11
	currentIndex := 0
	var joltage []int
	for i := remainingbatteries; i >= 0; i-- {
		highestJoltage, place := findHigestNumberWithinRange(batteries[currentIndex : len(batteries)-i])
		joltage = append(joltage, highestJoltage)
		currentIndex += place + 1
	}
	//fmt.Println("Joltage array:", joltage)

	stringNumber := helpers.IntArrayToString(joltage)
	number, _ := strconv.Atoi(stringNumber)
	fmt.Println("Found one:", number)
	return number
}

func findHigestNumberWithinRange(numberRange []int) (number int, place int) {
	highestNumber := 0
	placeIndex := 0
	for i, number := range numberRange {
		if number > highestNumber {
			highestNumber = number
			placeIndex = i
		}
	}
	return highestNumber, placeIndex
}

// The total output joltage is now much larger: 987654321111 + 811111111119 + 434234234278 + 888911112111 = 3121910778619.
//Found one: 9876543211111
//Found one: 8111111111119
//Found one: 4234234234278
//Found one: 8881911112111
//Sum: 31103799668619
