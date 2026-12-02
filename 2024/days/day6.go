package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
)

const right = "right"
const left = "left"
const up = "up"
const down = "down"

var directions = [4]string{right, down, left, up}
var directionsMapIntString = make(map[int]string)
var directionsMapStringInt = make(map[string]int)

type mapstruct struct {
	mapstruct map[helpers.Coordinate]helpers.Element
}

func Day6() {
	lines := helpers.LineReader(helpers.Input + "6")
	elementMap := helpers.CreateElementMapFromText(lines)

	directionsMapIntString[0] = right
	directionsMapIntString[1] = down
	directionsMapIntString[2] = left
	directionsMapIntString[3] = up

	directionsMapStringInt[right] = 0
	directionsMapStringInt[down] = 1
	directionsMapStringInt[left] = 2
	directionsMapStringInt[up] = 3

	//fmt.Println(TraverseMap(lines, elementMap))
	TestForLoops(lines, elementMap)
}

func TestForLoops(lines []string, elementMap map[helpers.Coordinate]helpers.Element) {
	totalLoops := 0
	traversedTimes := 0
	traversedTimes++
	fmt.Println("Creating maps")
	var allElementsMaps []mapstruct
	for _, element := range elementMap {

		if element.Value == "." {
			allElementsMaps = append(allElementsMaps, CreateNewMap(element.Coordinate, elementMap))

		}

	}
	fmt.Println("Finished creating maps")
	for i, mapstruct := range allElementsMaps {
		isLoop := TraverseMap(lines, mapstruct.mapstruct)
		if isLoop {
			totalLoops++
		}
		if i%1000 == 0 {
			progress := (i / len(allElementsMaps)) * 100
			fmt.Println("Progress: ", progress, "%")
		}
	}
	fmt.Println(" FOUND ", totalLoops, " Loops, traversed: ", traversedTimes, " length of map: ", len(elementMap))

}

func CreateNewMap(coordinate helpers.Coordinate, elementMap map[helpers.Coordinate]helpers.Element) mapstruct {
	newElementMap := make(map[helpers.Coordinate]helpers.Element)
	for _, element := range elementMap {
		if coordinate == element.Coordinate {
			newElement := helpers.Element{Value: "#", Coordinate: coordinate}
			newElementMap[coordinate] = newElement
			//fmt.Println("Changing ONE")
		} else {
			newElementMap[element.Coordinate] = element
		}
	}
	return mapstruct{mapstruct: newElementMap}
}

func MoveOneStep(currentPosition helpers.Coordinate, currentDirection string, elementMap map[helpers.Coordinate]helpers.Element) (helpers.Coordinate, string) {
	// Locate next element

	// Find out if its blocked path.

	nextElement, nextCoordinate := getNextElement(elementMap, currentPosition, currentDirection)
	if nextElement != "#" {
		if nextElement != "." && len(nextElement) != 0 && nextElement != "^" {
			panic("Should not happen " + nextElement)
		}
		//fmt.Println("Going one step ", currentDirection, "to: ", nextCoordinate)
		return nextCoordinate, currentDirection
	}

	if nextElement == "#" {
		//Blocked
		for i := 1; i < len(directions); i++ {
			currentDirectionAsInt := directionsMapStringInt[currentDirection]
			newDirection := directionsMapIntString[(currentDirectionAsInt+i)%4]
			nextElement, nextCoordinate := getNextElement(elementMap, currentPosition, newDirection)

			if nextElement != "#" {
				return nextCoordinate, newDirection
			}
		}
		fmt.Println(currentPosition, currentDirection, elementMap)
		fmt.Println("IS BLOCKED FROM STARTINGPOINT")
		return currentPosition, currentDirection
		//fmt.Println("Trying new direction: ", newDirection)

		//return MoveOneStep(currentPosition, newDirection, elementMap)

	} else {
		// not blocked
		panic("Should not happen 2")
	}

}

func getNextElement(elementMap map[helpers.Coordinate]helpers.Element, currentPosition helpers.Coordinate, currentDirection string) (string, helpers.Coordinate) {
	var nextElement string
	var nextCoordinate helpers.Coordinate
	if currentDirection == up {
		nextCoordinate = helpers.Coordinate{Y: currentPosition.Y - 1, X: currentPosition.X}
		nextElement = elementMap[nextCoordinate].Value
	}
	if currentDirection == down {
		nextCoordinate = helpers.Coordinate{Y: currentPosition.Y + 1, X: currentPosition.X}
		nextElement = elementMap[nextCoordinate].Value
	}
	if currentDirection == left {
		nextCoordinate = helpers.Coordinate{Y: currentPosition.Y, X: currentPosition.X - 1}
		nextElement = elementMap[nextCoordinate].Value
	}
	if currentDirection == right {
		nextCoordinate = helpers.Coordinate{Y: currentPosition.Y, X: currentPosition.X + 1}
		nextElement = elementMap[nextCoordinate].Value
	}
	return nextElement, nextCoordinate
}

func TraverseMap(lines []string, elementMap map[helpers.Coordinate]helpers.Element) bool {
	startingPosition := helpers.LocateStartingPosition(lines, "^")
	visitedMap := helpers.CreateBooleanMapFromText(lines, false)
	visitedMap[startingPosition] = true
	currentPosition := startingPosition
	currentDirection := up
	numberOfSteps := 0
	totalNewVisited := 0
	acceptableDiscrepancy := 1700 //TESTED SO NO LOOP IS BIGGER
	for {

		nextPosition, newDirection := MoveOneStep(currentPosition, currentDirection, elementMap)

		if len(elementMap[nextPosition].Value) == 0 {
			// We know he is out of the map and thus not loop break
			break
		}
		if nextPosition == currentPosition {
			fmt.Println("ITS A BOX ")
			return true
		}
		numberOfSteps++
		if !visitedMap[nextPosition] {
			totalNewVisited++
		}
		visitedMap[nextPosition] = true
		currentDirection = newDirection
		currentPosition = nextPosition

		// CHECK IF IN LOOP
		if numberOfSteps-totalNewVisited > acceptableDiscrepancy {
			return true
		}
	}
	//totalVisited := 0
	//for _, v := range visitedMap {
	//	if v {
	//		totalVisited++
	//	}
	//}
	//fmt.Println(totalVisited)
	return false

}
