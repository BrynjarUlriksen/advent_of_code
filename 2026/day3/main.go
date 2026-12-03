package main

import (
	"fmt"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	treeMap, xLength, yLength := helpers.ReadFileReturnMap("input.txt")
	_ = xLength
	_ = yLength
	totalNumberOfSquaresPart2 := 0
	totalNumberOfSquaresPart1 := 0
	done := false
	for x := range xLength {
		if done {
			break
		}
		for y := range yLength {
			if done {
				break
			}
			point := helpers.Point2D{X: x, Y: y}
			if treeMap[point] == "#" {
				totalNumberOfSquaresPart1 += calculateSquaresPart1(treeMap, point, xLength, yLength)

				totalNumberOfSquaresPart2 += calculateSquaresPart2(treeMap, point, xLength, yLength)
			}
		}
	}
	println(totalNumberOfSquaresPart1)
	println(totalNumberOfSquaresPart2)
	fmt.Printf("Total number of squares: %d\n", totalNumberOfSquaresPart1+totalNumberOfSquaresPart2)
}

func calculateSquaresPart1(treeMap map[helpers.Point2D]string, point helpers.Point2D, xLength, yLength int) int {
	squares := 0
	for i := 1; i <= xLength; i++ {
		pointRight := helpers.Point2D{X: point.X + i, Y: point.Y}
		pointDown := helpers.Point2D{X: point.X, Y: point.Y + i}
		pointTogether := helpers.Point2D{X: point.X + i, Y: point.Y + i}
		if point.X+i > xLength || point.Y+i > yLength {
			break
		}
		//fmt.Print(pointRight, pointDown, pointTogether)
		//fmt.Println("Map: ", treeMap[pointRight], treeMap[pointDown], treeMap[pointTogether])

		if treeMap[pointRight] == "#" && treeMap[pointDown] == "#" && treeMap[pointTogether] == "#" {
			squares++
		}

	}
	//fmt.Println("squares from point ", point, ": ", squares)
	return squares // Placeholder, replace with actual calculation
}

func calculateSquaresPart2(treeMap map[helpers.Point2D]string, point helpers.Point2D, xLength, yLength int) int {
	var possibleTopRightPoints = []helpers.Point2D{}
	for x := point.X + 1; x <= xLength; x++ {
		for y := point.Y + 1; y <= yLength; y++ {
			if treeMap[helpers.Point2D{X: x, Y: y}] == "#" {
				possibleTopRightPoints = append(possibleTopRightPoints, helpers.Point2D{X: x, Y: y})
			}
		}
	}
	//fmt.Println("Current point: ", point)
	square := 0
	for _, possiblePoint := range possibleTopRightPoints {
		//fmt.Println("Possible top right point: ", possiblePoint)
		xDiff := possiblePoint.X - point.X
		yDiff := possiblePoint.Y - point.Y

		//we have point + possible top right points, now we need to check if there exists a bottom right and left point to form a square
		bottomRightPoint := helpers.Point2D{X: possiblePoint.X - yDiff, Y: possiblePoint.Y + xDiff}
		bottomLeftPoint := helpers.Point2D{X: point.X - yDiff, Y: point.Y + xDiff}
		if treeMap[bottomRightPoint] == "#" && treeMap[bottomLeftPoint] == "#" {
			square++
		}
	}

	return square
}
