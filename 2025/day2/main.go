package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	fmt.Println("Hello, World!")
	lines := helpers.ReadFileReturnLines("data.txt")
	intervals := strings.Split(lines[0], ",")
	sum := 0
	for _, interval := range intervals {
		StartEnd := strings.Split(interval, "-")
		start, _ := strconv.Atoi(StartEnd[0])
		end, _ := strconv.Atoi(StartEnd[1])
		for i := start; i <= end; i++ {
			//part1(i, &sum)
			part2(i, &sum)
		}
	}

	fmt.Println("Sum:", sum)
}

func part2(number int, sum *int) {
	numberAsString := strconv.Itoa(number)
	for i := 0; i < len(numberAsString)/2; i++ {
		possibleNumber := numberAsString[:i+1]
		if repeats(numberAsString, possibleNumber) {
			fmt.Println("Found one:", numberAsString, "with part:", possibleNumber)
			*sum = *sum + number
			return
		}

	}

}

func repeats(wholeNumber string, partNumber string) bool {
	partNumberLen := len(partNumber)
	i := partNumberLen
	for {
		// if we go past the length of the whole number, we know it doesnt repeat
		if i+partNumberLen > len(wholeNumber) {
			return false
		}
		// if the next part doesnt match, we know it doesnt repeat
		if wholeNumber[i:i+partNumberLen] != partNumber {
			return false
		}
		i += partNumberLen

		// if we reached the end, we know it repeats
		if i == len(wholeNumber) {
			return true
		}

	}

}

func part1(number int, sum *int) {
	numberAsString := strconv.Itoa(number)
	if len(numberAsString)%2 == 0 {
		firstHalf := numberAsString[:len(numberAsString)/2]
		secondHalf := numberAsString[len(numberAsString)/2:]
		if firstHalf == secondHalf {
			fmt.Println("Found one:", numberAsString)
			*sum = *sum + number
		}
	}
}
