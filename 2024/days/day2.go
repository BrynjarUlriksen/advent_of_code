package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
	"math"
	"strconv"
)

func Day2() {
	lines := helpers.LineReader(helpers.Input + "2")
	reports := helpers.SplitStringLinesIntoNumberArray(lines)
	numberOfSafeReports := 0
	for _, report := range reports {
		Dangerous, _, _ := isDangerous(report)
		if Dangerous {
			alternativeLists := generateXListsFromReport(report)
			for _, alternativeList := range alternativeLists {
				danger2, _, _ := isDangerous(alternativeList)
				if !danger2 {
					numberOfSafeReports++
					break
				}
			}
			//fmt.Println(report, " Is dangerous: ", reason, " at ", problemIndex)
			// var secondChanceOne []int
			// var secondChanceTwo []int
			// if problemIndex == 0 {
			// 	secondChanceOne = report[1:]
			// } else {
			// 	firstHalf := report[:problemIndex]
			// 	secondHalf := report[problemIndex+1:]
			// 	secondChanceOne = append(firstHalf, secondHalf...)
			// 	if i == 743 {
			// 		fmt.Println("TEST: ", report, firstHalf, secondHalf, secondChanceOne)
			// 	}
			// }
			// firstHalf := report[:problemIndex+1]
			// secondHalf := report[problemIndex+2:]
			// secondChanceTwo = append(firstHalf, secondHalf...)
			// DangerousOne, reason, _ := isDangerous(secondChanceOne)
			// DangerousTwo, _, _ := isDangerous(secondChanceTwo)
			// _ = DangerousTwo
			// if !DangerousOne {
			// 	fmt.Println("FOUND ANOTHER ONE")
			// 	numberOfSafeReports++
			// } else {
			// 	fmt.Println(report, " Modified: ", secondChanceOne, " Is still dangerous after removing number:", report[problemIndex], " index: ", problemIndex, ", ", reason)

			// }

		} else {
			numberOfSafeReports++
		}
	}
	fmt.Println("Total number of safe reports: ", numberOfSafeReports)
}

func isDangerous(report []int) (bool, string, int) {
	var ShouldIncrease bool
	if report[0] == report[1] {
		//Its dangerous
		return true, "First two numbers are equal.", 0
	} else if report[0] < report[1] {
		ShouldIncrease = true
	} else {
		ShouldIncrease = false
	}
	numberOfErrors := 0
	for i, leftNumber := range report {
		if i == len(report)-1 {
			break
		}
		rightNumber := report[i+1]
		//Check if its increasing or decreasing
		if BreaksRule1(ShouldIncrease, leftNumber, rightNumber) {
			reason := "Breaks rule 1. " + strconv.Itoa(leftNumber) + ", " + strconv.Itoa(rightNumber)
			numberOfErrors++
			_ = reason
			//return true, reason, i
		}
		if BreaksRule2(leftNumber, rightNumber) {
			reason := "Breaks rule 2. " + strconv.Itoa(leftNumber) + ", " + strconv.Itoa(rightNumber)
			numberOfErrors++
			_ = reason
			//return true, reason, i
		}
	}
	if numberOfErrors > 0 {
		return true, "", numberOfErrors
	}

	return false, "", -1
}

func BreaksRule2(leftNumber, rightNumber int) bool {
	if leftNumber == rightNumber {
		return true
	}
	absValue := math.Abs(float64(leftNumber) - float64(rightNumber))
	return absValue > 3
}

func BreaksRule1(ShouldIncrease bool, leftNumber, rightNumber int) bool {
	if ShouldIncrease && leftNumber > rightNumber {
		return true
	}
	if !ShouldIncrease && leftNumber < rightNumber {
		return true
	}
	return false
}

func generateXListsFromReport(report []int) [][]int {
	var newLists [][]int
	var newList []int
	for indexToBeIgnore := range report {
		for index, value := range report {
			if index != indexToBeIgnore {
				newList = append(newList, value)
			}

		}
		newLists = append(newLists, newList)
		newList = []int{}
	}

	return newLists
}
