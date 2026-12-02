package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
	"math"
)

func Day8() {
	text := helpers.LineReader(helpers.InputF(8))
	elementMap := helpers.CreateElementMapFromText(text)
	antiNodeMap := helpers.CreateBooleanMapFromText(text, false)
	var xBound = len(text[0])
	var yBound = len(text)
	antennaMap := findAntennas(elementMap)
	for _, coordinates := range antennaMap {
		antiNodeMap = locateAntiNodesV2(coordinates, yBound, xBound, antiNodeMap)

	}
	totalAntiNodes := 0
	for coor, element := range antiNodeMap {
		if element {
			fmt.Println(coor)
			totalAntiNodes++
		}
	}
	PrintMap(antiNodeMap, xBound, yBound)
	fmt.Println("total: ", totalAntiNodes)
}

func locateAntiNodes(coordinates []helpers.Coordinate, yBoundary, xBoundary int, antiNodeMap map[helpers.Coordinate]bool) map[helpers.Coordinate]bool {
	for i := 0; i < len(coordinates); i++ {
		coordinate := coordinates[i]
		for j := 0; j < len(coordinates); j++ {
			if j < i {
				continue
			}
			otherCoordinate := coordinates[j]
			deltaX := int(math.Abs(float64(coordinate.X - otherCoordinate.X)))
			deltaY := int(math.Abs(float64(coordinate.Y - otherCoordinate.Y)))

			test1 := helpers.Coordinate{X: coordinate.X - deltaX, Y: coordinate.Y - deltaY}
			test2 := helpers.Coordinate{X: coordinate.X + deltaX, Y: coordinate.Y + deltaY}
			test7 := helpers.Coordinate{X: coordinate.X + deltaX, Y: coordinate.Y - deltaY}
			test8 := helpers.Coordinate{X: coordinate.X - deltaX, Y: coordinate.Y + deltaY}
			test3 := helpers.Coordinate{X: otherCoordinate.X - deltaX, Y: otherCoordinate.Y - deltaY}
			test4 := helpers.Coordinate{X: otherCoordinate.X + deltaX, Y: otherCoordinate.Y + deltaY}
			test5 := helpers.Coordinate{X: otherCoordinate.X + deltaX, Y: otherCoordinate.Y - deltaY}
			test6 := helpers.Coordinate{X: otherCoordinate.X - deltaX, Y: otherCoordinate.Y + deltaY}
			var tests []helpers.Coordinate
			tests = append(tests, test1)
			tests = append(tests, test2)
			tests = append(tests, test3)
			tests = append(tests, test4)
			tests = append(tests, test5)
			tests = append(tests, test6)
			tests = append(tests, test7)
			tests = append(tests, test8)

			for _, test := range tests {
				if test.X != coordinate.X && test.X != otherCoordinate.X && test.Y != coordinate.Y && test.Y != otherCoordinate.Y {
					if test.X >= xBoundary || test.Y >= yBoundary || test.X < 0 || test.Y < 0 {
						continue
					}
					antiNodeMap[test] = true
				}
			}

		}
	}
	return antiNodeMap
}

func locateAntiNodesV2(coordinates []helpers.Coordinate, yBoundary, xBoundary int, antiNodeMap map[helpers.Coordinate]bool) map[helpers.Coordinate]bool {
	fmt.Println("------------")
	fmt.Println(coordinates)
	fmt.Println("------------")

	for i := 0; i < len(coordinates); i++ {
		coordinate := coordinates[i]
		var tests []helpers.Coordinate

		for j := 0; j < len(coordinates); j++ {

			otherCoordinate := coordinates[j]

			deltaX := int(math.Abs(float64(coordinate.X - otherCoordinate.X)))
			deltaY := int(math.Abs(float64(coordinate.Y - otherCoordinate.Y)))
			if deltaX == 0 && deltaY == 0 {
				continue
			}
			fmt.Println("coordinate: ", coordinate, " Checking against: ", otherCoordinate)

			fmt.Println(" DeltaY: ", deltaY, "deltaX: ", deltaX)
			if deltaX == 0 && deltaY != 0 {
				//direction up down
				if false {
					fmt.Println("sup")

					for i := 0; i < (yBoundary); i++ {
						newAntiNode := helpers.Coordinate{X: coordinate.X, Y: coordinate.Y + deltaY*i}
						newAntiNodeOpposite := helpers.Coordinate{X: coordinate.X, Y: coordinate.Y - deltaY*i}
						tests = append(tests, newAntiNode)
						tests = append(tests, newAntiNodeOpposite)
					}
				}

			} else if deltaY == 0 && deltaX != 0 {
				//direction left right
				if false {
					fmt.Println("yo")
					for i := 0; i < (xBoundary); i++ {
						newAntiNode := helpers.Coordinate{X: coordinate.X + deltaX*i, Y: coordinate.Y}
						newAntiNodeOpposite := helpers.Coordinate{X: coordinate.X - deltaX*i, Y: coordinate.Y}
						tests = append(tests, newAntiNode)
						tests = append(tests, newAntiNodeOpposite)
					}
				}

			} else if deltaY > 0 {
				//    /
				if true {
					fmt.Println("ye")
					fmt.Println(coordinate, otherCoordinate)
					dx := coordinate.X - otherCoordinate.X
					dy := coordinate.Y - otherCoordinate.Y
					fmt.Println(dx, dy)
					for i := 0; i < (xBoundary); i++ {
						newAntiNode := helpers.Coordinate{X: coordinate.X + dx*i, Y: coordinate.Y + dy*i}
						//newAntiNodeOpposite := helpers.Coordinate{X: coordinate.X - dx*i, Y: coordinate.Y - dy*i}
						fmt.Println("downwards: ", newAntiNode)
						//fmt.Println("upwards: ", newAntiNodeOpposite)
						tests = append(tests, newAntiNode)
						//tests = append(tests, newAntiNodeOpposite)
					}
				}
				// } else if coordinate.Y-otherCoordinate.Y < 0 {
				// 	// \
				// 	if false {
				// 		fmt.Println("Hei")
				// 		for i := 0; i < (xBoundary); i++ {
				// 			newAntiNode := helpers.Coordinate{X: coordinate.X + deltaX*i, Y: coordinate.Y + deltaY*i}
				// 			newAntiNodeOpposite := helpers.Coordinate{X: coordinate.X - deltaX*i, Y: coordinate.Y - deltaY*i}
				// 			fmt.Println("downwards: ", newAntiNode)
				// 			fmt.Println("upwards: ", newAntiNodeOpposite)
				// 			tests = append(tests, newAntiNode)
				// 			tests = append(tests, newAntiNodeOpposite)
				// 		}
				// 	}
			}

			for _, test := range tests {
				if test.X >= xBoundary || test.Y >= yBoundary || test.X < 0 || test.Y < 0 {
					continue
				}
				antiNodeMap[test] = true
			}
		}

	}
	return antiNodeMap
}

func PrintMap(mapToPrint map[helpers.Coordinate]bool, xBound, yBound int) {
	for y := 0; y < yBound; y++ {
		for x := 0; x < xBound; x++ {
			coord := helpers.Coordinate{X: x, Y: y}
			if mapToPrint[coord] {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
}

func findAntennas(elementMap map[helpers.Coordinate]helpers.Element) map[string][]helpers.Coordinate {
	m := make(map[string][]helpers.Coordinate)
	for _, element := range elementMap {
		if element.Value != "." {
			m[element.Value] = append(m[element.Value], element.Coordinate)
		}
	}
	fmt.Println(m)
	return m
}
