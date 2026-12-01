package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	answer := Executepart2()
	fmt.Println("Answer:", answer)
}

// func main() {
// 	input := "data.txt"
// 	data := helpers.ReadFileReturnLines(input)
// 	var points []helpers.Point2D
// 	points = helpers.ParseDataToPoints(data, "2D").([]helpers.Point2D)
// 	//fmt.Println("creating map")
// 	//mapOfTiles := creteTileMap(points)
// 	bordersX, bordersY := createBorders(points)
// 	fmt.Println("bordersX:", len(bordersX), "bordersY:", len(bordersY))

// 	//paintborders(bordersX, bordersY)
// 	fmt.Println("borders created")
// 	//helpers.PrintMap(mapOfTiles)
// 	//fmt.Println("map creating complete, starting work")

// 	distances := []distanceType{}
// 	for _, point := range points {
// 		for _, otherPoint := range points {
// 			// Use Manhattan (grid) distance instead of Euclidean
// 			areal := calculateArea(point, otherPoint)
// 			newDistance := distanceType{Point1: point, Point2: otherPoint, Areal: areal}
// 			//fmt.Println("Checking points ", point.String(), " and ", otherPoint.String(), " distance: ", distance)
// 			if areal == 0 {
// 				continue
// 			}
// 			distances = append(distances, newDistance)

// 		}
// 	}

// 	fmt.Println("gone trough points just takes time, sorting now")
// 	loadPossible := input == "data.txt"
// 	// Try to load sorted data from file
// 	var sorted []distanceType
// 	if loadedData, err := loadSortedData("storedSorted.txt"); err == nil && loadPossible {

// 		fmt.Println("Loaded sorted data from file")
// 		sorted = loadedData

// 	} else {
// 		fmt.Println("Sorting data (file not found or invalid):", err)
// 		sorted = helpers.SortSlice(distances, func(a, b distanceType) bool {
// 			return a.Areal > b.Areal
// 		})
// 		// Save sorted data to file
// 		if loadPossible {
// 			if err := saveSortedData("storedSorted.txt", sorted); err != nil {
// 				fmt.Println("Warning: Failed to save sorted data:", err)
// 			} else {
// 				fmt.Println("Saved sorted data to file")
// 			}
// 		}
// 	}

// 	for elementIndex, element := range sorted {
// 		// pick the first (largest distance) rectangle whose corners are inside borders
// 		if rectangleIsInsideLegalBorders(element, bordersX, bordersY) {
// 			fmt.Println("Found biggest legal rectangle at index ", elementIndex, " with distance ", element.Areal, " between points ", element.Point1.String(), " and ", element.Point2.String())
// 			calculateArea(element.Point1, element.Point2)

// 			break
// 		}
// 	}

// 	//fmt.Println("sorted 0 ", sorted[0].distance)

// 	//	fmt.Println("Biggest distance is: ", biggestDistance, " between points ", point1.String(), " and ", point2.String())

// }

func paintborders(bordersX map[int][]int, bordersY map[int][]int) {
	mapOfBorders := make(map[helpers.Point2D]string)
	for x, border := range bordersX {
		start := border[0]
		end := border[1]
		for y := start; y <= end; y++ {
			point := helpers.Point2D{X: x, Y: y}
			mapOfBorders[point] = "#"
		}
	}
	for y, border := range bordersY {
		start := border[0]
		end := border[1]
		for x := start; x <= end; x++ {
			point := helpers.Point2D{X: x, Y: y}
			mapOfBorders[point] = "#"
		}
	}
	fmt.Println("Printing borders:")
	helpers.PrintMap(mapOfBorders)
}

func rectangleIsInsideLegalBorders(element distanceType, bordersX map[int][]int, bordersY map[int][]int) bool {
	point1 := element.Point1
	point2 := element.Point2
	fmt.Println("checking rectangle between: ", point1, " and ", point2, " with areal ", element.Areal)

	// Get rectangle bounds
	minX, maxX := point1.X, point2.X
	if minX > maxX {
		minX, maxX = maxX, minX
	}
	minY, maxY := point1.Y, point2.Y
	if minY > maxY {
		minY, maxY = maxY, minY
	}

	// For each Y level in the rectangle, check if the rectangle's X range is valid
	for y := minY; y <= maxY; y++ {
		// Check if this Y level has a border definition
		if span, exists := bordersY[y]; exists {
			// The valid X range for this Y is [span[0], span[1]]
			// Rectangle's X range [minX, maxX] must be within this span
			if minX < span[0] || maxX > span[1] {
				return false
			}
		} else {
			// No border at this Y level - this Y is likely outside
			// Check using point-in-polygon for at least the edges
			if !pointIsInsideBorders(helpers.Point2D{X: minX, Y: y}, bordersX, bordersY) {
				return false
			}
			if !pointIsInsideBorders(helpers.Point2D{X: maxX, Y: y}, bordersX, bordersY) {
				return false
			}
		}
	}

	fmt.Println("FOUND POINT", element)
	return true
}

func pointIsInsideBorders(point helpers.Point2D, bordersX map[int][]int, bordersY map[int][]int) bool {
	// Check if point is within any vertical border span (bordersX)
	if span, exists := bordersX[point.X]; exists {
		// Point is on a vertical border line - check if Y is within span
		if point.Y >= span[0] && point.Y <= span[1] {
			return true
		}
	}

	// Check if point is within any horizontal border span (bordersY)
	if span, exists := bordersY[point.Y]; exists {
		// Point is on a horizontal border line - check if X is within span
		if point.X >= span[0] && point.X <= span[1] {
			return true
		}
	}

	// Point is not on border - use ray casting in BOTH directions to be more robust
	// Count crossings along X axis (vertical borders)
	crossingsX := 0
	for x, span := range bordersX {
		if x > point.X {
			if point.Y >= span[0] && point.Y <= span[1] {
				crossingsX++
			}
		}
	}

	// Count crossings along Y axis (horizontal borders)
	crossingsY := 0
	for y, span := range bordersY {
		if y > point.Y {
			if point.X >= span[0] && point.X <= span[1] {
				crossingsY++
			}
		}
	}

	// Point is inside only if it's inside according to BOTH ray casting directions
	return crossingsX%2 == 1 && crossingsY%2 == 1
}

func createBorders(points []helpers.Point2D) (map[int][]int, map[int][]int) {
	levelMapX := make(map[int][]int)
	levelMapY := make(map[int][]int)
	for _, point := range points {
		levelMapX[point.X] = append(levelMapX[point.X], point.Y)
		levelMapY[point.Y] = append(levelMapY[point.Y], point.X)
	}
	for x, levels := range levelMapX {
		min := levels[0]
		max := levels[0]
		for _, level := range levels {
			if level < min {
				min = level
			}
			if level > max {
				max = level
			}
		}
		levelMapX[x] = []int{min, max}
	}
	for y, levels := range levelMapY {
		min := levels[0]
		max := levels[0]
		for _, level := range levels {
			if level < min {
				min = level
			}
			if level > max {
				max = level
			}
		}
		levelMapY[y] = []int{min, max}
	}
	return levelMapX, levelMapY
}

// buildValidRangesForY creates a map where for each Y level, we store all valid X ranges
// A range is valid if all points along that X span at that Y level are inside the borders
func buildValidRangesForY(bordersX map[int][]int, bordersY map[int][]int) map[int][][2]int {
	// Find the full extent of Y coordinates
	minY, maxY := 999999, -999999
	for y := range bordersY {
		if y < minY {
			minY = y
		}
		if y > maxY {
			maxY = y
		}
	}

	validRanges := make(map[int][][2]int)

	for y := minY; y <= maxY; y++ {
		// Check if this Y level has a direct border definition
		if span, exists := bordersY[y]; exists {
			// The valid X range for this Y is the span from the border
			validRanges[y] = [][2]int{{span[0], span[1]}}
		}
	}

	return validRanges
}

type distanceType struct {
	Point1 helpers.Point2D `json:"point1"`
	Point2 helpers.Point2D `json:"point2"`
	Areal  int             `json:"areal"`
}

func mainPart1() {
	data := helpers.ReadFileReturnLines("data.txt")
	var points []helpers.Point2D
	points = helpers.ParseDataToPoints(data, "2D").([]helpers.Point2D)
	biggestDistance := 0.0
	point1 := helpers.Point2D{}
	point2 := helpers.Point2D{}
	for _, point := range points {
		for _, otherPoint := range points {
			distance := point.EuclideanDistance(otherPoint)
			if distance > biggestDistance {
				biggestDistance = distance
				point1 = point
				point2 = otherPoint
			}
		}
	}
	println("Biggest distance is: ", biggestDistance, " between points ", point1.String(), " and ", point2.String())
	calculateArea(point1, point2)
}

func calculateArea(point1, point2 helpers.Point2D) int {
	var width, height, xdiff, ydiff int
	if point1.Y > point2.Y {
		ydiff = point1.Y - point2.Y
	} else {
		ydiff = point2.Y - point1.Y
	}
	if point1.X > point2.X {
		xdiff = point1.X - point2.X
	} else {
		xdiff = point2.X - point1.X
	}
	width = xdiff + 1
	height = ydiff + 1
	areal := width * height
	return int(areal)

}

func loadSortedData(filename string) ([]distanceType, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var sorted []distanceType
	if err := json.Unmarshal(data, &sorted); err != nil {
		return nil, err
	}

	return sorted, nil
}

func saveSortedData(filename string, sorted []distanceType) error {
	data, err := json.MarshalIndent(sorted, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}
