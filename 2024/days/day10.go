package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
	"strconv"
)

func Day10() {
	lines := helpers.LineReader(helpers.InputF(10))
	elementMap := helpers.CreateElementMapFromText(lines)

	startingPositions := helpers.LocateAllOfType("0", elementMap)
	fmt.Println(startingPositions)

	totalSum := 0
	for _, startingPosition := range startingPositions {
		test := traverseMapPart2(startingPosition, elementMap)
		//m := make(map[helpers.Coordinate]bool)
		fmt.Println("Test")
		fmt.Println(test)
		totalSum += test
		//if startingPosition.Coordinate.X != 2 || startingPosition.Coordinate.Y != 0 {
		//	continue
		//}
		//var hikes int
		//m, hikes = traverseMap(startingPosition, elementMap, m)
		//fmt.Println("Startingposition: ", startingPosition.Coordinate, " has score: ", hikes)
		//totalSum += hikes
	}
	i := 0
	//fmt.Println(m)
	//for _, e := range m {
	//	_ = e
	//	i++
	//}
	fmt.Print(i, totalSum)
}

func traverseMap(position helpers.Element, elementMap map[helpers.Coordinate]helpers.Element, hikeMap map[helpers.Coordinate]bool) (map[helpers.Coordinate]bool, int) {
	//fmt.Println("Im at ", position.Coordinate)
	numberOfHikes := 0

	var positions []helpers.Element

	west := elementMap[helpers.Coordinate{X: position.Coordinate.X - 1, Y: position.Coordinate.Y}]
	east := elementMap[helpers.Coordinate{X: position.Coordinate.X + 1, Y: position.Coordinate.Y}]
	north := elementMap[helpers.Coordinate{X: position.Coordinate.X, Y: position.Coordinate.Y - 1}]
	south := elementMap[helpers.Coordinate{X: position.Coordinate.X, Y: position.Coordinate.Y + 1}]
	positions = append(positions, west)
	positions = append(positions, east)
	positions = append(positions, north)
	positions = append(positions, south)
	for _, positionElement := range positions {

		if positionElement.Value == "9" && position.Value == "8" {
			if !hikeMap[positionElement.Coordinate] {
				fmt.Println("Reached a new hike!")

				numberOfHikes++

			}
			hikeMap[positionElement.Coordinate] = true
		} else if position.Value != "" && position.Value != "." && positionElement.Value != "" && positionElement.Value != "." {

			positionValue, err := strconv.Atoi(position.Value)
			helpers.Error(err)
			positionElementValue, err := strconv.Atoi(positionElement.Value)
			helpers.Error(err)

			if positionElementValue == positionValue+1 {
				nHikes := 0
				hikeMap, nHikes = traverseMap(positionElement, elementMap, hikeMap)
				numberOfHikes += nHikes
			}
		}
	}

	return hikeMap, numberOfHikes

}

func traverseMapPart2(position helpers.Element, elementMap map[helpers.Coordinate]helpers.Element) int {
	numberOfHikes := 0

	var positions []helpers.Element

	west := elementMap[helpers.Coordinate{X: position.Coordinate.X - 1, Y: position.Coordinate.Y}]
	east := elementMap[helpers.Coordinate{X: position.Coordinate.X + 1, Y: position.Coordinate.Y}]
	north := elementMap[helpers.Coordinate{X: position.Coordinate.X, Y: position.Coordinate.Y - 1}]
	south := elementMap[helpers.Coordinate{X: position.Coordinate.X, Y: position.Coordinate.Y + 1}]
	positions = append(positions, west)
	positions = append(positions, east)
	positions = append(positions, north)
	positions = append(positions, south)
	for _, positionElement := range positions {

		if positionElement.Value == "9" && position.Value == "8" {
			fmt.Println("Reached a hike!")
			numberOfHikes++
		} else if position.Value != "" && position.Value != "." && positionElement.Value != "" && positionElement.Value != "." {

			positionValue, err := strconv.Atoi(position.Value)
			helpers.Error(err)
			positionElementValue, err := strconv.Atoi(positionElement.Value)
			helpers.Error(err)

			if positionElementValue == positionValue+1 {
				numberOfHikes += traverseMapPart2(positionElement, elementMap)
			}
		}
	}

	return numberOfHikes

}
