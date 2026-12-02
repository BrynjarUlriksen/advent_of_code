package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
	"math"
	"sort"
	"strconv"
	"strings"
)

func Day1() {
	fmt.Println("Day 1 starting")
	input := helpers.LineReader(helpers.Input + "1")
	var numbersAsString []string
	var leftColumn []float64
	var rightColumn []float64
	for _, numbers := range input {
		numbersAsString = strings.Split(numbers, " ")

		num1, err := strconv.Atoi(numbersAsString[0])
		helpers.Error(err)
		num2, err := strconv.Atoi(numbersAsString[3])
		helpers.Error(err)
		leftColumn = append(leftColumn, float64(num1))
		rightColumn = append(rightColumn, float64(num2))

	}
	sort.Float64s(leftColumn)
	sort.Float64s(rightColumn)

	calculateLikenessFromSortedList(leftColumn, rightColumn)
	//calculateDifference(leftColumn, rightColumn)

}

func calculateDifference(leftColumn, rightColumn []float64) {
	var totalDifference = 0.0
	for i, leftNumber := range leftColumn {
		rightNumber := rightColumn[i]
		difference := math.Abs(leftNumber - rightNumber)
		//fmt.Println("Numbers ", leftNumber, " and ", rightNumber, " has difference: ", difference)
		totalDifference += difference
	}
	fmt.Println(int(totalDifference))

}

func calculateLikenessFromSortedList(leftColumn, rightColumn []float64) {
	var totalLikeness = 0.0
	for _, leftNumber := range leftColumn {
		index := sort.Search(len(rightColumn), func(i int) bool { return rightColumn[i] >= leftNumber })
		numberOfTimes := HowManyNumbers(rightColumn, index, leftNumber)
		totalLikeness += leftNumber * float64(numberOfTimes)
	}
	fmt.Println(int(totalLikeness))

}

func HowManyNumbers(rightColumn []float64, startingIndex int, comparisonValue float64) int {
	numberOfTimes := 0
	for _, value := range rightColumn[startingIndex:] {
		if value == comparisonValue {
			numberOfTimes++
		} else {
			break
		}
	}
	fmt.Println(comparisonValue, " is ", numberOfTimes, " in right column")
	return numberOfTimes
}
