package main

import (
	"fmt"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	fmt.Println("Hello, World!")
	data := "data.txt"
	paperMap, xlength, ylength := helpers.ReadFileReturnMap(data)
	accessibleMap, _, _ := helpers.ReadFileReturnMap(data)
	accessibleRolls := 0
	helpers.PrintMap(paperMap)
	for {
		changed := false
		for y := range ylength {
			for x := range xlength {
				isAccessible := checkAccessible(helpers.Point2D{X: x, Y: y}, paperMap, xlength, ylength)
				if isAccessible == 1 {
					paperMap[helpers.Point2D{X: x, Y: y}] = "X"
					changed = true
					accessibleRolls++
				}

			}
		}
		if !changed {
			break
		}
	}
	fmt.Println("Accessible Rolls:", accessibleRolls)
	helpers.PrintMap(accessibleMap)
}

func checkAccessible(point helpers.Point2D, paperMap map[helpers.Point2D]string, xlength, ylength int) int {
	if paperMap[point] != "@" {
		return 0
	}
	cutoff := 4
	adjacentRolls := 0

	var points []helpers.Point2D

	upLeftPoint := helpers.Point2D{X: point.X - 1, Y: point.Y - 1}
	upPoint := helpers.Point2D{X: point.X, Y: point.Y - 1}
	upRightPoint := helpers.Point2D{X: point.X + 1, Y: point.Y - 1}

	downLeftPoint := helpers.Point2D{X: point.X - 1, Y: point.Y + 1}
	downPoint := helpers.Point2D{X: point.X, Y: point.Y + 1}
	downRightPoint := helpers.Point2D{X: point.X + 1, Y: point.Y + 1}

	leftPoint := helpers.Point2D{X: point.X - 1, Y: point.Y}
	rightPoint := helpers.Point2D{X: point.X + 1, Y: point.Y}

	points = append(points, upLeftPoint, upPoint, upRightPoint, leftPoint, rightPoint, downLeftPoint, downPoint, downRightPoint)

	for _, adjacentPoint := range points {
		//fmt.Println("Checking point:", adjacentPoint)
		if paperMap[adjacentPoint] == "@" {
			adjacentRolls++
			//fmt.Println("Found adjacent roll at:", adjacentPoint)
		}
	}

	if adjacentRolls >= cutoff {
		return 0
	}
	return 1
}
