package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
	"sort"
	"strconv"
	"strings"
)

type operator struct {
	reference string
	number1   int
	number2   int
	done      bool
	index     int
}

var multiply string = "mul("
var do string = "do()"
var dont string = "don't()"
var middleOfNumbers string = ","
var endOfNumbers string = ")"

func Day3() {
	text := helpers.FileReader(helpers.Input + "3")

	//expectedFlow = append(expectedFlow, startOfNumbers, middleOfNumbers, endOfNumbers)
	dos := LocateDosAndDonts(text, do)
	donts := LocateDosAndDonts(text, dont)
	mapOfDos := CreateDosDontMap(dos, donts, len(text))
	_ = mapOfDos
	Commands := LocateCommands(text)
	//currentPos = newPostion
	fmt.Println(Commands)
	value := 0
	for _, command := range Commands {
		if mapOfDos[command.index] {
			value += command.number1 * command.number2

		}
	}
	fmt.Println(value)
}

func CreateDosDontMap(dos, dont []int, lengthofText int) []bool {
	enabled := true
	var enabledMap []bool
	for i := range lengthofText {
		for _, do := range dos {
			if do == i {
				enabled = true
			}
		}
		for _, donot := range dont {
			if donot == i {
				enabled = false
			}
		}
		enabledMap = append(enabledMap, enabled)
	}
	fmt.Println(enabledMap)
	return enabledMap
}

func LocateDosAndDonts(text string, locator string) []int {
	currentPosition := 0
	var dosStartingInt []int

	for {
		textToSearchTrough := text[currentPosition:]
		fmt.Println("TEXT TO SEARCH THROUGH: ", textToSearchTrough)
		if len(textToSearchTrough) < 8 {
			break
		}

		index := sort.Search(len(textToSearchTrough), func(i int) bool { return strings.Contains(textToSearchTrough[:i], locator) })
		//textwithPossibleCommandFirst := textToSearchTrough[index:]
		currentPosition += index
		if currentPosition >= len(text) {
			break
		}
		dosStartingInt = append(dosStartingInt, currentPosition)

	}
	fmt.Println(locator+": ", dosStartingInt)
	return dosStartingInt
}

func LocateCommands(text string) []operator {
	currentPosition := 0
	var operators []operator

	for {
		textToSearchTrough := text[currentPosition:]
		fmt.Println("TEXT TO SEARCH THROUGH: ", textToSearchTrough)
		if len(textToSearchTrough) < 8 {
			break
		}

		index := sort.Search(len(textToSearchTrough), func(i int) bool { return strings.Contains(textToSearchTrough[:i], multiply) })
		textwithPossibleCommandFirst := textToSearchTrough[index:]
		currentPosition += index
		fmt.Println("textwithPossibleCommandFirst: ", textwithPossibleCommandFirst)

		operator, newPostion := FindCommand(textwithPossibleCommandFirst, currentPosition)
		if operator.done {
			break
		} else if newPostion == -1 {
			currentPosition++
		} else {
			operators = append(operators, operator)
			currentPosition = newPostion
		}
	}

	return operators
}

func FindCommand(text string, currentPosition int) (operator, int) {

	middleIndex := sort.Search(len(text), func(i int) bool { return strings.Contains(text[:i], middleOfNumbers) })

	if middleIndex > 4 && middleIndex < len(text) {
		fmt.Println("not approved number, number 1 to long", middleIndex)
		return operator{done: false}, -1
	}

	endIndex := sort.Search(len(text), func(i int) bool { return strings.Contains(text[:i], endOfNumbers) })

	if endIndex-middleIndex > 4 && endIndex < len(text) {
		fmt.Println("not approved number, number 2 to long")

		return operator{done: false}, -1
	}
	fmt.Println(middleIndex, endIndex)
	if middleIndex >= len(text) || endIndex >= len(text) {
		fmt.Println("End of file")
		return operator{done: true}, -1
	}

	num1, err := strconv.Atoi(text[:middleIndex-1])
	helpers.Error(err)

	num2, err := strconv.Atoi(text[middleIndex : endIndex-1])
	helpers.Error(err)

	operator := operator{reference: multiply, number1: num1, number2: num2, index: currentPosition}

	fmt.Println(operator, endIndex+1)

	return operator, currentPosition + endIndex
}
