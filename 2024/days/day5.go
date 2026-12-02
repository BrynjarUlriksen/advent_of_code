package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
	"strconv"
	"strings"
)

type Day5KeyStruct struct {
	mainKey           int
	elementToBeBefore int
}

func Day5() {
	lines := helpers.LineReader(helpers.Input + "5")

	rulesAsString, inputAsString := helpers.SplitToTwo(lines)
	ruleMap := createRuleMap(rulesAsString)

	//rules := helpers.ConvertListToInt(rulesAsString, "|")
	//fmt.Println("RULES: ", rules)

	input := helpers.ConvertListToInt(inputAsString, ",")
	//fmt.Println("Input: ", input)
	//fmt.Println(ruleMap)
	//_ = input

	var invalidLines [][]int
	total := 0
	for _, line := range input {
		if IsValid(line, ruleMap) {
			//fmt.Println("line is valid : ", line)
			MiddleNumber := line[int(len(line)/2)]
			total += MiddleNumber
		} else {
			//fmt.Println("line is not valid : ", line)
			invalidLines = append(invalidLines, line)

		}
	}

	var fixedLines [][]int

	for _, line := range invalidLines {
		fixedLines = append(fixedLines, fixLineV2(line, ruleMap))
	}

	total = 0
	for _, line := range fixedLines {
		MiddleNumber := line[int(len(line)/2)]
		total += MiddleNumber
	}

	//fmt.Println(fixLineV2(invalidLines[0], ruleMap))
	fmt.Println(total)

}

func fixLineV2(line []int, rulemap map[Day5KeyStruct]bool) []int {
	fmt.Println("Line to be fixed: ", line)
	isValid := false
	broke := false
	for {
		if isValid {
			break
		}
		for i, element := range line {

			for j, nextElement := range line[i:] {
				key := Day5KeyStruct{mainKey: element, elementToBeBefore: nextElement}
				if rulemap[key] {

					fmt.Println("Broke rule: ", key, "indexes: ", i, j)
					line[j+i] = element
					line[i] = nextElement
					broke = true
					break
				}
				if i == len(line)-1 {
					isValid = true
				}
			}
			if broke {
				broke = false
				break
			}
		}
		fmt.Println("Line after 1 iteration: ", line)
	}
	return line
}

func fixLine(line []int, rulemap map[Day5KeyStruct]bool) []int {
	var correctedLine []int
	for _, element := range line {
		fmt.Println("Current corrected line: ", correctedLine)
		if len(correctedLine) == 0 {
			correctedLine = append(correctedLine, element)
			continue
		}
		fmt.Println("Element to check: ", element, correctedLine)

		for index, correctedLineElement := range correctedLine {
			newKey := Day5KeyStruct{mainKey: element, elementToBeBefore: correctedLineElement}
			if rulemap[newKey] {
				fmt.Println("Broke rule ", newKey)
				correctedLine = insertInto(correctedLine, index-1, element)

			} else if correctedLine[len(correctedLine)-1] != element {
				fmt.Println("HERRIO")
				correctedLine = append(correctedLine, element)
			}
		}
		fmt.Println("finished 1 for loop corrected line: ", correctedLine)

	}
	return correctedLine
}

func insertInto(correctedLine []int, indexToBeInserted, element int) []int {
	var newLine []int

	for index, value := range correctedLine {
		if indexToBeInserted == index || indexToBeInserted == -1 {
			fmt.Println("match : ", index, value)
			newLine = append(newLine, value)

			newLine = append(newLine, element)
		} else if element == value {

		} else {
			newLine = append(newLine, value)
		}
	}
	fmt.Println("NEWLINE AFTER INSERTINTO: ", newLine)
	return newLine
}

func IsValid(line []int, ruleMap map[Day5KeyStruct]bool) bool {
	var elementsBefore []int
	for _, element := range line {
		keysToTest := createKeys(element, elementsBefore)
		for _, key := range keysToTest {
			if ruleMap[key] {
				//Should be after, is before
				return false
			}
		}
		elementsBefore = append(elementsBefore, element)
	}

	return true
}

func createKeys(element int, elementsBefore []int) []Day5KeyStruct {
	returnKeys := []Day5KeyStruct{}
	for _, elementBefore := range elementsBefore {
		newKey := Day5KeyStruct{mainKey: element, elementToBeBefore: elementBefore}
		returnKeys = append(returnKeys, newKey)
	}
	return returnKeys
}

func createRuleMap(rules []string) map[Day5KeyStruct]bool {
	m := make(map[Day5KeyStruct]bool)
	for _, rule := range rules {
		splitted := strings.Split(rule, "|")
		key, err := strconv.Atoi(splitted[0])
		helpers.Error(err)
		value, err := strconv.Atoi(splitted[1])
		helpers.Error(err)
		newKey := Day5KeyStruct{mainKey: key, elementToBeBefore: value}

		m[newKey] = true
	}
	return m
}
