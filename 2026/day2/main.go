package main

import (
	"strings"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	line := helpers.ReadFileReturnLines("input.txt")
	//repeatingPattern := []string{"r", "o", "y", "g", "b", "v"}
	//repeatingPattern := []int{1, 2, 3, 4, 5, 6}
	patternMap := map[string]int{
		"r": 1,
		"o": 2,
		"y": 3,
		"g": 4,
		"b": 5,
		"v": 6,
	}
	// reversePatternMap := map[int]string{
	// 	1: "r",
	// 	2: "o",
	// 	3: "y",
	// 	4: "g",
	// 	5: "b",
	// 	6: "v",
	// }

	lineArray := strings.Split(line[0], "")
	currentPosition := "r"
	totalDistance := 0
	distanceThisJump := 0
	part1 := false
	if part1 {
		for _, nextValue := range lineArray {
			nextValueInt := patternMap[nextValue]
			currentValueInt := patternMap[currentPosition]
			if nextValueInt < currentValueInt {
				nextValueInt += 6
			}
			distanceThisJump = (nextValueInt - currentValueInt)
			if distanceThisJump > 6 {
				distanceThisJump -= 6
			}
			//fmt.Print("current position: ", currentPosition, " ", currentValueInt, " nextposition: ", nextValue, " ", nextValueInt)

			if distanceThisJump == 0 {
				distanceThisJump = 6
			}
			totalDistance += distanceThisJump
			currentPosition = nextValue
			//fmt.Println("total distance: ", totalDistance, "distance this jump: ", distanceThisJump)
		}
		println(totalDistance)
	}

	countValues := make(map[string]int, 0)
	for _, nextValue := range lineArray {
		countValues[nextValue]++

	}
	// PART 2 was faster to do specifically in my case in the head, instead of building an algo around it.
	total := 0
	total += countValues["v"] * 6
	total += 5
	total += (countValues["b"] - 1) * 6
	total += 5
	total += (countValues["g"] - 1) * 6
	total += 4
	total += (countValues["o"] - 1) * 6
	total += 5
	total += (countValues["r"] - 1) * 6
	println(total)

}
