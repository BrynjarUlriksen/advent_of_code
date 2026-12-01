package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	file, err := os.Open("data.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	//mapOfDataPart1 := createMapPart1(file)
	mapOfDataPart2 := createMapPart2(file)
	for k, v := range mapOfDataPart2 {
		println("Key:", k, "Value:", strings.Join(v, ","))
	}
	calculateSum(mapOfDataPart2)
}

func createMapPart2(file *os.File) map[int][]string {
	scanner := bufio.NewScanner(file)
	mapOfDataPart2 := make(map[int][]string)

	var grid = make(map[helpers.Point2D]string)
	y := 0
	xLength := 0
	for scanner.Scan() {
		line := scanner.Text()
		lines := strings.Split(line, "")
		xLength = len(lines)
		for x, v := range lines {
			grid[helpers.Point2D{Y: y, X: x}] = v
		}
		y++
	}
	mapKey := 0
	finished := false
	for x := xLength - 1; x >= 0; x-- {
		thisNumber := ""
		mathSign := ""
		for j := 0; j < y; j++ {
			currentPlace := helpers.Point2D{Y: j, X: x}
			currentValue, exists := grid[currentPlace]
			if !exists {
				fmt.Println("No value at", currentPlace)
				panic("should exist")
			}
			if currentValue == " " {
				continue
			}
			if currentValue == "+" || currentValue == "*" {
				finished = true
				mathSign = currentValue
			} else {
				thisNumber = thisNumber + currentValue
			}

		}
		mapOfDataPart2[mapKey] = append(mapOfDataPart2[mapKey], thisNumber)
		if finished {
			mapOfDataPart2[mapKey] = append(mapOfDataPart2[mapKey], mathSign)
			mathSign = ""
			mapKey++
			finished = false
		}
	}
	helpers.PrintMap(grid)

	return mapOfDataPart2
}

func createMapPart1(file *os.File) map[int][]string {
	scanner := bufio.NewScanner(file)
	mapOfDataPart1 := make(map[int][]string)
	for scanner.Scan() {
		line := scanner.Text()
		splitted := strings.Split(line, " ")
		var lineWithoutSpaces []string
		for _, v := range splitted {
			if v != " " && v != "" {
				lineWithoutSpaces = append(lineWithoutSpaces, v)
			}
		}
		for i, v := range lineWithoutSpaces {
			mapOfDataPart1[i] = append(mapOfDataPart1[i], v)
		}
	}
	return mapOfDataPart1
}

func calculateSum(mapOfData map[int][]string) {
	totalSum := 0
	for _, v := range mapOfData {
		//println("Key:", k, "Value:", strings.Join(v, ","))
		lastValue := v[len(v)-1]
		//println("Last value for key", k, "is", lastValue)
		sum := 0

		for i := 0; i < len(v)-1; i++ {
			intValue, err := strconv.Atoi(v[i])
			if err != nil {
				continue
			}
			switch lastValue {
			case "+":
				sum += intValue
			case "*":
				if sum == 0 {
					sum = 1
				}
				sum = sum * intValue
			default:
				panic("Unknown operation")

			}

		}

		//println("Sum for key", k, "is", sum)
		totalSum += sum
	}
	println("Total sum:", totalSum)

}
