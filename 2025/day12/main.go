package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	lines := helpers.ReadFileReturnLines("data.txt")
	var boxLines []string
	var spaceLines []string
	for _, line := range lines {
		if len(line) < 10 {
			boxLines = append(boxLines, line)
		} else {
			spaceLines = append(spaceLines, line)
		}
	}
	box := 0
	boxMap := make(map[int][]string)
	for _, line := range boxLines {
		if strings.Contains(line, ":") {
			box, _ = strconv.Atoi(strings.Split(line, ":")[0])
			continue
		}
		if line == "" {
			continue
		}
		boxMap[box] = append(boxMap[box], line)
	}

	for boxNumber, content := range boxMap {
		m, _, _ := helpers.CreateMapFromLines(content)
		fmt.Println("box:", boxNumber)
		helpers.PrintMap(m)
	}

	isInside := 0
	for _, line := range spaceLines {
		numberOfthrees := 0

		grid := strings.Split(line, ":")
		gridXY := strings.Split(grid[0], "x")
		x, _ := strconv.Atoi(gridXY[0])
		y, _ := strconv.Atoi(gridXY[1])
		fmt.Println("Space:", x, "x", y)

		numberOfBoxed := strings.Split(grid[1], " ")
		fmt.Println("numerOfBoxed: ", numberOfBoxed)
		for _, v := range numberOfBoxed {
			v = strings.TrimSpace(v)
			if v == "" {
				continue
			}
			fmt.Println("v:", v)
			sum, err := strconv.Atoi(v)
			if err != nil {
				panic("wtjee")
			}
			numberOfthrees += sum
		}

		fmt.Println("numberOfthrees: ", numberOfthrees)

		numberOfTreesInHeight := math.Floor(float64(y) / 3)
		numberOfTreesInWidth := math.Floor(float64(x) / 3)
		totalNumberOfTrees := int(numberOfTreesInHeight * numberOfTreesInWidth)
		fmt.Println("totalNumberOfTrees: ", totalNumberOfTrees)
		if totalNumberOfTrees >= numberOfthrees {
			isInside++
		}

	}

	fmt.Println("NumberOfInside: ", isInside)

}
