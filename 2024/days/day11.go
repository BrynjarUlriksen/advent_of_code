package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
	"strconv"
	"strings"
)

type mapType struct {
	exists         bool
	amount         int
	value          string
	proccecedValue []string
}

func Day11() {
	lineInput := helpers.FileReader(helpers.InputF(11))

	numberOfBlinks := 75
	//numberOfBlinks := 1
	//partNumber := 500000
	m := make(map[string]int)

	line := strings.Split(lineInput, " ")

	//lineAltered := alterLine(line)
	for _, v := range line {
		//num, err := strconv.Atoi(v)
		//helpers.Error(err)
		m[v] = 1
	}
	// m[0] = line
	// id := 1
	// fmt.Println(line)
	for i := 0; i < numberOfBlinks; i++ {
		newMap := make(map[string]int)

		for key, v := range m {
			processedElements := alterElement(key)
			for _, processedElement := range processedElements {
				amount, ok := newMap[processedElement]
				if ok {
					newMap[processedElement] = amount + v
				} else {
					newMap[processedElement] = v

				}
			}

		}
		m = newMap
		// 	for z, v := range m {
		// 		if len(v) > partNumber {
		// 			oldLine := v[:partNumber]
		// 			newLine := v[partNumber:]
		// 			m[z] = oldLine
		// 			m[id] = newLine
		// 			id++
		// 		}
		// 	}
		// 	numOfPartisions := int(len(m))
		// 	fmt.Println("numOfPartisions: ", numOfPartisions)

		// 	channel := make(chan dataStruct, numOfPartisions)
		// 	wg := new(sync.WaitGroup)

		// 	fmt.Println("starting workers")
		// 	for i, partLine := range m {
		// 		wg.Add(1)
		// 		go func() {
		// 			defer wg.Done()
		// 			alterLine(partLine, &channel, i)
		// 		}()

		// 	}
		// 	fmt.Println("workers working")
		// 	wg.Wait()
		// 	fmt.Println("workers done")
		// 	close(channel)

		// 	highestId := 0
		// 	for messages := range channel {
		// 		m[messages.id] = messages.line
		// 	}
		// 	fmt.Println("Mapping complete", highestId)

		// 	//fmt.Println("Line after ", numberOfBlinks, " alteration:")
		fmt.Println("done with line", i+1, " of ", numberOfBlinks)
	}
	sum := 0
	for _, v := range m {
		sum += v
	}
	fmt.Println("Number of stones: ", sum)
}

type dataStruct struct {
	id   int
	line []string
}

func alterLine(line []string) []string {
	var newLine []string
	for _, element := range line {
		num, err := strconv.Atoi(element)
		helpers.Error(err)
		if num == 0 {
			newLine = append(newLine, "1")
		} else if len(element)%2 == 0 {
			leftHalf := element[:len(element)/2]
			rightHalf := element[len(element)/2:]
			newLine = append(newLine, leftHalf)
			rightHalfNum, err := strconv.Atoi(rightHalf)
			helpers.Error(err)

			newLine = append(newLine, strconv.Itoa(rightHalfNum))
		} else {
			newElement := strconv.Itoa(num * 2024)
			newLine = append(newLine, newElement)
		}
	}
	//fmt.Println("AlteredLine: ", newLine)
	// datastruct := dataStruct{id: id, line: newLine}
	// *dataChannel <- datastruct
	return newLine

}

func alterElement(element string) []string {
	var newLine []string
	num, err := strconv.Atoi(element)
	helpers.Error(err)
	if num == 0 {
		newLine = append(newLine, "1")
	} else if len(element)%2 == 0 {
		leftHalf := element[:len(element)/2]
		rightHalf := element[len(element)/2:]
		newLine = append(newLine, leftHalf)
		rightHalfNum, err := strconv.Atoi(rightHalf)
		helpers.Error(err)

		newLine = append(newLine, strconv.Itoa(rightHalfNum))
	} else {
		newElement := strconv.Itoa(num * 2024)
		newLine = append(newLine, newElement)
	}
	return newLine

}
