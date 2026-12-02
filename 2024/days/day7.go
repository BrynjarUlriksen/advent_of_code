package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
	"strconv"
	"strings"
)

var plussConst = "+"
var multiplyConst = "*"

func Day7() {
	lines := helpers.LineReader(helpers.InputF(7))
	fmt.Println(lines)
	sum := 0
	for _, line := range lines {
		sum += isValid(line)
	}
	fmt.Println(sum)

}

func isValid(line string) int {
	//fmt.Println("line to test: ", line)
	var validOperators = []string{plussConst, multiplyConst}
	splittedString := strings.Split(line, ":")
	targetSum, _ := strconv.Atoi(splittedString[0])
	equation := helpers.SplitStringLineIntoNumberArray(splittedString[1])

	numberOfOperators := len(equation)

	cases := generateCases2(numberOfOperators, validOperators)
	for _, possibleSolution := range cases {
		sum := equation[0]
		for i := 0; i < len(possibleSolution)-1; i++ {
			if possibleSolution[i] == plussConst {
				sum += equation[i+1]
			}
			if possibleSolution[i] == multiplyConst {
				sum = sum * equation[i+1]
			}
			if possibleSolution[i] == "|" {
				sumAsString := strconv.Itoa(sum)
				nextAsString := strconv.Itoa(equation[i+1])
				sumString := sumAsString + nextAsString

				numb, err := strconv.Atoi(sumString)
				helpers.Error(err)
				sum = numb
			}
		}

		if sum == targetSum {
			//fmt.Println("Line checks out: ", line)

			return targetSum
		}
	}
	return 0
}

func generateCases(numberOfOperators int, validOperators []string) [][]string {
	// GENERERER IKKE ALLE CASES:
	// 	totalCases := math.Pow(float64(numberOfOperators), float64(len(validOperators)))
	// 	fmt.Println(numberOfOperators, " number of operations has ", totalCases)
	var allCases = [][]string{}
	// 	for index := range int(totalCases) {
	// 		var newCase = []string{validOperators[index%len(validOperators)]}
	// 		allCases = append(allCases, newCase)
	// 	}

	// 	numberOfIterations := numberOfOperators - 1
	// 	shift := 0
	// 	for {
	// 		if numberOfIterations == 0 {
	// 			break
	// 		}
	// 		for index := range int(totalCases) {
	// 			allCases[index] = append(allCases[index], validOperators[((index+shift)%len(validOperators))%len(validOperators)])
	// 		}

	// 		numberOfIterations--
	// 		shift++
	// 	}
	// 	fmt.Println("all cases: ", allCases)
	allCases = append(allCases, []string{"+"})
	allCases = append(allCases, []string{"*"})
	for index := range numberOfOperators - 1 {
		_ = index
		for i := range allCases {
			var newOption []string

			newOption = append(newOption, allCases[i]...)

			newOption = append(newOption, "*")
			allCases = append(allCases, newOption)
			allCases[i] = append(allCases[i], "+")

		}

	}

	fmt.Println(numberOfOperators, " has these solutions:  ", allCases)
	return allCases
}

func generateCases2(numberOfOperators int, validOperators []string) [][]string {
	var allCases = [][]string{}
	allCases = append(allCases, []string{"+"})
	allCases = append(allCases, []string{"*"})
	allCases = append(allCases, []string{"|"})

	//fmt.Println("pre generate: ", allCases)
	for index := range numberOfOperators - 1 {
		_ = index
		for i := range allCases {
			var newOption []string
			var newOption2 []string
			var newOption3 []string
			//fmt.Println("All cases: ", allCases)

			newOption = append(newOption, allCases[i]...)
			newOption2 = append(newOption2, allCases[i]...)
			newOption3 = append(newOption3, allCases[i]...)

			newOption = append(newOption, "*")
			newOption2 = append(newOption2, "|")
			newOption3 = append(newOption3, "+")

			//fmt.Println("newoption: ", newOption)
			//fmt.Println("newoption2: ", newOption2)

			allCases = append(allCases, newOption)
			allCases = append(allCases, newOption2)
			allCases[i] = newOption3
			//fmt.Println("AllcasesI", allCases[i])

			//fmt.Println("One iteration: ", allCases)
		}

	}

	//	fmt.Println(numberOfOperators, " has these solutions:  ", allCases)
	return allCases
}
