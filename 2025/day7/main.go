package main

import (
	"fmt"
	"strconv"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	mapOfData, xLength, yLength := helpers.ReadFileReturnMap("data.txt")
	fmt.Println(xLength, yLength)
	//helpers.PrintMap(mapOfData)
	startPosition := helpers.FindPositionInMap(mapOfData, "S")

	count := traverseTreePart2(mapOfData, startPosition, xLength, yLength)
	fmt.Println("Count of paths:", count)
	//helpers.PrintMap(mapOfData)

}

func traverseTree(mapOfData map[helpers.Point2D]string, start helpers.Point2D, xlength, ylength int) int {
	downFromPoint := helpers.Point2D{X: start.X, Y: start.Y + 1}
	if downFromPoint.Y >= ylength {
		fmt.Println("Reached bottom of map")
		return 0
	}

	switch mapOfData[downFromPoint] {
	case ".":
		fmt.Println("Found open space down")
		mapOfData[downFromPoint] = "|"
		return traverseTree(mapOfData, downFromPoint, xlength, ylength)
	case "^":
		fmt.Println("Found splitter")
		leftFromPoint := helpers.Point2D{X: start.X - 1, Y: start.Y + 1}
		rightFromPoint := helpers.Point2D{X: start.X + 1, Y: start.Y + 1}
		countLeft := 0
		countRight := 0
		if leftFromPoint.X >= 0 {
			if mapOfData[leftFromPoint] == "." {
				mapOfData[leftFromPoint] = "|"
				countLeft = traverseTree(mapOfData, leftFromPoint, xlength, ylength)
			}
		}
		if rightFromPoint.X < xlength {
			if mapOfData[rightFromPoint] == "." {
				mapOfData[rightFromPoint] = "|"
				countRight = traverseTree(mapOfData, rightFromPoint, xlength, ylength)
			}
		}
		return countLeft + countRight + 1
	default:
		fmt.Println("Hit a wall or visited point")
		return 0

	}
}

func traverseTreePart2(mapOfData map[helpers.Point2D]string, start helpers.Point2D, xlength, ylength int) int {
	mapOfData[start] = "1"
	// for each row
	for y := 1; y < ylength; y++ {
		for x := 0; x < xlength; x++ {
			point := helpers.Point2D{X: x, Y: y}
			pointAbove := helpers.Point2D{X: x, Y: y - 1}
			if pointAboveHasValue(pointAbove, mapOfData) && mapOfData[point] == "." {
				mapOfData[point] = mapOfData[pointAbove]
			} else if pointAboveHasValue(pointAbove, mapOfData) && pointAboveHasValue(point, mapOfData) {
				valueAbove, _ := strconv.Atoi(mapOfData[pointAbove])
				currentValue, _ := strconv.Atoi(mapOfData[point])
				mapOfData[point] = strconv.Itoa(valueAbove + currentValue)

			} else if mapOfData[point] == "^" && pointAboveHasValue(pointAbove, mapOfData) {
				valueAbove, _ := strconv.Atoi(mapOfData[pointAbove])
				leftPoint := helpers.Point2D{X: x - 1, Y: y}
				rightPoint := helpers.Point2D{X: x + 1, Y: y}
				if leftPoint.X >= 0 {
					leftValue, err := strconv.Atoi(mapOfData[leftPoint])
					if err == nil {
						mapOfData[leftPoint] = strconv.Itoa(leftValue + valueAbove)

					} else {
						mapOfData[leftPoint] = strconv.Itoa(valueAbove)
					}

				}
				if rightPoint.X < xlength {

					rightValue, err := strconv.Atoi(mapOfData[rightPoint])

					if err == nil {
						mapOfData[rightPoint] = strconv.Itoa(rightValue + valueAbove)
					} else {
						mapOfData[rightPoint] = strconv.Itoa(valueAbove)
					}
				}

			}
		}
	}
	// send down the value

	// If you hit a splitter, split the value in two and send down both paths with +1 each
	helpers.PrintMap(mapOfData)
	sum := 0
	for x := 0; x < xlength; x++ {
		bottomPoint := helpers.Point2D{X: x, Y: ylength - 1}
		value, err := strconv.Atoi(mapOfData[bottomPoint])
		strconv.Itoa(value)
		if err == nil {
			sum += value
		}
	}
	fmt.Println("Sum at bottom:", sum)
	return 0
}

func pointAboveHasValue(pointAbove helpers.Point2D, mapOfData map[helpers.Point2D]string) bool {
	_, err := strconv.Atoi(mapOfData[pointAbove])
	if err != nil {
		return false
	}
	return true

}

func getValueFromMap(mapOfData map[helpers.Point2D]string, point helpers.Point2D) string {
	v := mapOfData[point]
	if v == "S" {
		return "1"
	} else if v == "." {
		return "0"
	} else if v == "^" {
		return "^"
	} else {
		return v
	}
}
