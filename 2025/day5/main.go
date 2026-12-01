package main

import (
	"fmt"
	"strconv"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	lines := helpers.ReadFileReturnLines("data.txt")
	var freshFoodRanges []string
	var availableFoodIDs []int
	BlankLine := false
	for _, line := range lines {
		if line == "" {
			BlankLine = true
			break
		}
		if !BlankLine {
			freshFoodRanges = append(freshFoodRanges, line)
		} else {
			foodId, err := strconv.Atoi(line)
			if err != nil {
				panic(err)
			}
			availableFoodIDs = append(availableFoodIDs, foodId)

		}

	}
	//part1(freshFoodRanges, availableFoodIDs)
	rangesList := []Range{}
	var oldRange []Range
	first := true
	i := 1
	for {
		fmt.Println("Iteration:", i)
		i++

		if !first {
			newFreshFoodRange := convertRangesListToStrings(rangesList)
			freshFoodRanges = newFreshFoodRange
			rangesList = []Range{}

		}
		first = false

		for _, freshFoodRange := range freshFoodRanges {
			point := getPoint(freshFoodRange)
			fmt.Println("Proccessing point: ", point)

			index := pointIsOverlapping(point, rangesList)
			if index == -1 {

				if !pointIsInList(point, rangesList) {
					rangesList = append(rangesList, point)
					fmt.Println("adding new range: ", point, "len is now:", len(rangesList))
				} else {
					fmt.Println("point is already fully covered, skipping: ", point)
					continue
				}

			} else {
				fmt.Println("overlapping with existing range: ", rangesList[index])
				existingRange := rangesList[index]
				fmt.Println("expanding range: ", existingRange)
				if point.start < existingRange.start {

					existingRange.start = point.start
				}
				if point.end > existingRange.end {

					existingRange.end = point.end
				}
				fmt.Println("expanded range: ", existingRange)
				rangesList[index] = existingRange
			}
		}

		if oldAndNewAreEqual(oldRange, rangesList) {
			fmt.Println("No changes detected, breaking")
			break
		} else {
			oldRange = make([]Range, len(rangesList))
			copy(oldRange, rangesList)
		}
	}
	fmt.Println("Merged ranges:", rangesList)

	calculateTotalFreshFoodIDs(rangesList)

}

func oldAndNewAreEqual(oldRange []Range, rangesList []Range) bool {
	fmt.Println("OldRange")
	printRange(oldRange)
	fmt.Println("NewRange")
	printRange(rangesList)
	for _, value := range oldRange {
		exists := doesPointExist(value, rangesList)
		if !exists {
			fmt.Println(value)
			return false
		}
	}
	for _, value := range rangesList {
		exists := doesPointExist(value, oldRange)
		if !exists {
			fmt.Println(value)
			return false
		}
	}
	return true
}

func printRange(Range []Range) {
	for _, v := range Range {
		fmt.Print(v)
	}
	fmt.Println("")
}

func doesPointExist(point Range, rangesList []Range) bool {
	for _, value := range rangesList {
		if point.start == value.start && point.end == value.end {
			return true
		}
	}
	return false
}

func convertRangesListToStrings(rangesList []Range) []string {
	var points []string
	for _, value := range rangesList {

		point := fmt.Sprintf("%v-%v", value.start, value.end)
		points = append(points, point)

	}
	return points
}

func calculateTotalFreshFoodIDs(rangesList []Range) {
	sum := 0
	for _, r := range rangesList {
		sum += r.end - r.start + 1
	}
	fmt.Println("Total fresh food IDs:", sum)
}

type Range struct {
	start int
	end   int
}

func part1(freshFoodRanges []string, availableFoodIDs []int) {
	freshFoodMap := make(map[string]Range)
	for _, freshFoodRange := range freshFoodRanges {
		StartEnd := helpers.StringLineToNumberArray(freshFoodRange, "-")
		start := StartEnd[0]
		end := StartEnd[1]
		newRange := Range{start: start, end: end}
		freshFoodMap[freshFoodRange] = newRange
	}
	sum := 0
	for _, foodId := range availableFoodIDs {

		for _, value := range freshFoodMap {
			if foodId >= value.start && foodId <= value.end {
				sum += 1
				break

			}

		}
	}
	fmt.Println("Sum of fresh food IDs:", sum)
}

func getPoint(point string) Range {
	StartEnd := helpers.StringLineToNumberArray(point, "-")
	start := StartEnd[0]
	end := StartEnd[1]
	newRange := Range{start: start, end: end}
	return newRange
}

func pointIsOverlapping(point Range, rangesList []Range) int {
	for i, existingRange := range rangesList {
		if point.start < existingRange.start && point.end <= existingRange.end && point.end >= existingRange.start {
			return i
		}
		if point.start >= existingRange.start && point.end > existingRange.end && point.start <= existingRange.end {
			return i
		}
		if point.start < existingRange.start && point.end > existingRange.end {
			return i
		}
	}
	return -1

}

func pointIsInList(point Range, rangesList []Range) bool {
	for _, existingRange := range rangesList {
		if point.start >= existingRange.start && point.end <= existingRange.end {
			return true
		}
	}
	return false
}
