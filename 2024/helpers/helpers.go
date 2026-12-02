package helpers

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

var TestInput = "testInput/day"
var Input = "input/day"

type Element struct {
	Value      string
	Row        int // y
	Column     int //x
	Coordinate Coordinate
}
type Coordinate struct {
	Y int
	X int
}

func TestInputF(day int) string {
	return "testInput/day" + strconv.Itoa(day)
}
func InputF(day int) string {
	return "input/day" + strconv.Itoa(day)
}

func FileReader(filename string) (input string) {
	b, err := os.ReadFile(filename)
	Error(err)
	input = string(b)
	return
}

func LineReader(filename string) (input []string) {
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	// optionally, resize scanner's capacity for lines over 64K, see next example
	// const maxCapacity int = longLineLen  // your required line length
	//buf := make([]byte, maxCapacity)
	//scanner.Buffer(buf, maxCapacity)
	for scanner.Scan() {
		input = append(input, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	return
}

func Error(err error) {
	if err != nil {
		panic(err)
	}
}

func SplitStringLinesIntoNumberArray(lines []string) [][]int {
	var listAsString [][]string
	var list []int
	var CompleteList [][]int
	for _, line := range lines {
		listAsString = append(listAsString, strings.Split(line, " "))

	}
	for _, stringList := range listAsString {
		for _, stringValue := range stringList {
			if len(stringValue) == 0 {
				continue
			}
			intNumber, err := strconv.Atoi(stringValue)
			Error(err)
			list = append(list, intNumber)
		}
		if len(list) != 0 {
			CompleteList = append(CompleteList, list)
		}
		list = []int{}

	}
	return CompleteList
}
func LocateAllOfType(input string, elementMap map[Coordinate]Element) []Element {
	var allElements []Element
	for _, v := range elementMap {
		if v.Value == input {
			allElements = append(allElements, v)
		}
	}
	return allElements
}

func SplitStringLineIntoNumberArray(line string) []int {
	var list []int

	lineAsString := strings.Split(line, " ")

	for _, stringValue := range lineAsString {
		if len(stringValue) == 0 {
			continue
		}
		intNumber, err := strconv.Atoi(stringValue)
		Error(err)
		list = append(list, intNumber)
	}

	return list
}

func CreateElementMapFromText(rows []string) map[Coordinate]Element {
	m := make(map[Coordinate]Element)
	for rowNumber, row := range rows {
		splittedRow := strings.Split(row, "")
		for columnNumber, value := range splittedRow {
			newKey := Coordinate{X: columnNumber, Y: rowNumber}
			newLetter := Element{Value: value, Row: rowNumber, Column: columnNumber, Coordinate: newKey}
			m[newKey] = newLetter
		}
	}
	return m
}

func CreateBooleanMapFromText(rows []string, defaultBool bool) map[Coordinate]bool {
	m := make(map[Coordinate]bool)
	for rowNumber, row := range rows {
		splittedRow := strings.Split(row, "")
		for columnNumber := range splittedRow {
			newKey := Coordinate{X: columnNumber, Y: rowNumber}
			m[newKey] = defaultBool
		}
	}
	return m
}
func CreateBooleanMapFromTextIfElement(rows []string, comparison Element) map[Coordinate]bool {
	m := make(map[Coordinate]bool)
	for rowNumber, row := range rows {
		splittedRow := strings.Split(row, "")
		for columnNumber, el := range splittedRow {
			newKey := Coordinate{X: columnNumber, Y: rowNumber}
			if el == comparison.Value {
				m[newKey] = true
			} else {
				m[newKey] = false

			}

		}
	}
	return m
}

func SplitToTwo(lines []string) (first, second []string) {
	Splitted := true

	for _, line := range lines {
		if len(line) < 1 {
			Splitted = false
			fmt.Println("Switching to ", Splitted)
			continue
		}
		if Splitted {
			first = append(first, line)
		} else {
			second = append(second, line)
		}
	}
	return
}
func ConvertListToInt(lists []string, separator string) [][]int {
	returnList := [][]int{}
	for _, list := range lists {
		splitted := strings.Split(list, separator)
		newList := []int{}
		for _, value := range splitted {
			integer, err := strconv.Atoi(value)
			Error(err)
			newList = append(newList, integer)
		}
		returnList = append(returnList, newList)
	}
	return returnList
}

func LocateStartingPosition(lines []string, startingElement string) Coordinate {
	for y, line := range lines {
		for x, element := range line {
			if string(element) == startingElement {
				coordinate := Coordinate{X: x, Y: y}
				return coordinate
			}
		}
	}
	panic("cant find starting position")
}
