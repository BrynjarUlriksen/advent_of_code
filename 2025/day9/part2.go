package main

import (
	"strconv"
	"strings"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

type Edge struct {
	x1, y1, x2, y2 int64
}

func sort(a, b int64) (int64, int64) {
	if a < b {
		return a, b
	} else {
		return b, a
	}
}

func Executepart2() int64 {
	var result int64 = 0

	// var fileName string = "./day09/test_input_09.txt"
	var fileName string = "data.txt"
	fileContent := helpers.ReadFileReturnLines(fileName)

	redTiles := make([][]int64, 0)
	edges := make([]Edge, 0)

	firstParts := strings.Split(fileContent[0], ",")
	lastParts := strings.Split(fileContent[len(fileContent)-1], ",")
	var initX, initY = StringToInt64(firstParts[0]), StringToInt64(firstParts[1])
	var lastX, lastY = StringToInt64(lastParts[0]), StringToInt64(lastParts[1])

	for fromIdx := 0; fromIdx < len(fileContent)-1; fromIdx++ {
		fromParts := strings.Split(fileContent[fromIdx], ",")
		toParts := strings.Split(fileContent[fromIdx+1], ",")
		fX := StringToInt64(fromParts[0])
		fY := StringToInt64(fromParts[1])
		tX := StringToInt64(toParts[0])
		tY := StringToInt64(toParts[1])

		edges = append(edges, Edge{fX, fY, tX, tY})
		redTiles = append(redTiles, []int64{fX, fY}, []int64{tX, tY})
	}

	// close the polygon
	edges = append(edges, Edge{initX, initY, lastX, lastY})

	// does it intersect?
	var intersections = func(minX, minY, maxX, maxY int64) bool {
		for _, inter := range edges {
			iMinX, iMaxX := sort(inter.x1, inter.x2)
			iMinY, iMaxY := sort(inter.y1, inter.y2)
			if minX < iMaxX && maxX > iMinX && minY < iMaxY && maxY > iMinY {
				return true
			}
		}
		return false
	}

	manhattanDistance := func(a, b []int64) int64 {
		return abs64(a[0]-b[0]) + abs64(a[1]-b[1])
	}

	for fTIdx := 0; fTIdx < len(redTiles)-1; fTIdx++ {
		for tTIdx := fTIdx; tTIdx < len(redTiles); tTIdx++ {
			fromTile := redTiles[fTIdx]
			toTile := redTiles[tTIdx]
			minX, maxX := sort(fromTile[0], toTile[0])
			minY, maxY := sort(fromTile[1], toTile[1])
			// optimize with manhattan distance...
			manhattanDistance := manhattanDistance(fromTile, toTile)
			if manhattanDistance*manhattanDistance > result {
				if !intersections(minX, minY, maxX, maxY) {
					area := rectangleArea(fromTile[0], fromTile[1], toTile[0], toTile[1])
					if area > result {
						result = area
					}
				}
			}
		}
	}

	return result
}

func StringToInt64(value string) int64 {
	result, _ := strconv.ParseInt(value, 10, 64)
	return result
}

func abs64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func rectangleArea(x1, y1, x2, y2 int64) int64 {
	return (abs64(x2-x1) + 1) * (abs64(y2-y1) + 1)
}
