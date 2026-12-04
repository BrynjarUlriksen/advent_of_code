package main

import (
	"fmt"
	"strings"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	lines := helpers.ReadFileReturnLines("input.txt")

	tot := 0
	for _, line := range lines {

		tot += processLine(line)

	}
	println(tot)
	fmt.Println("part 2")
	var hugeLine string
	for _, line := range lines {
		hugeLine += line
	}
	fmt.Println(processLine(hugeLine))
}
func processLine(line string) int {
	patternEnd := 1
	lineAsString := strings.Split(line, "")
	for i := 0; i < len(lineAsString); i++ {
		// Process each character in the line
		if !isRepeatable(patternEnd, lineAsString) {
			patternEnd++
		} else {
			break
		}
	}
	//fmt.Println("line: ", line, " pattern: ", line[:patternEnd], "patternEnd: ", patternEnd)
	return patternEnd
}

func isRepeatable(patternEnd int, line []string) bool {
	// Implement the logic to determine if the character breaks the repeatable condition
	pattern := line[:patternEnd]
	pattern = strings.Split(strings.Join(line, ""), "")
	//fmt.Println("length: ", patternEnd)
	//fmt.Println("initial pattern: ", pattern)
	//fmt.Println("line: ", line)
	for j := patternEnd; j < len(line); j++ {
		placeInPattern := j % patternEnd
		lineChar := line[j]
		//fmt.Println("comparing lineChar: ", lineChar, " with pattern[placeInPattern]: ", pattern[placeInPattern], "j:", j)
		if pattern[placeInPattern] == "?" {
			pattern[placeInPattern] = line[j]

			//fmt.Println("changing ? to: ", line[j])
			continue
		}
		if pattern[placeInPattern] != lineChar && lineChar != "?" {
			//fmt.Println("returned false on pattern: ", line[:patternEnd])
			return false
		}

	}
	//fmt.Println("pattern: ", pattern)
	return true
}
