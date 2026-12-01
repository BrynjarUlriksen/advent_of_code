package main

import (
	helpers2026 "github.com/BrynjarUlriksen/advent_of_code/2026/helpers"
	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	part1 := false
	lines := helpers.ReadFileReturnLines("input.txt")

	intArray := helpers2026.LinesToInt(lines)
	intMap := make(map[int]int)
	for _, number := range intArray {
		intMap[number]++
	}
	sortedKeyValues := helpers2026.SortMapOnValue(intMap, false)
	if part1 {
		println(sortedKeyValues[0].Key * sortedKeyValues[1].Key * sortedKeyValues[2].Key)
	} else {
		println(sortedKeyValues[len(sortedKeyValues)-1].Key * sortedKeyValues[len(sortedKeyValues)-2].Key * sortedKeyValues[len(sortedKeyValues)-3].Key)
	}

}
