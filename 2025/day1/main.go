package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

type Dial struct {
	Point              int
	lowerLimit         int
	upperLimit         int
	triggeredCondition int
}

func main() {
	fmt.Println("Hello, World!")
	dial := Dial{Point: 50, lowerLimit: 0, upperLimit: 99}
	lines := ReadFileReturnLines("data.txt")
	fmt.Println(lines)
	for _, command := range lines {
		direction := command[0:1]
		steps, _ := strconv.Atoi(command[1:])
		dial.TurnDial(direction, steps)
	}
	fmt.Println("triggered: ", dial.triggeredCondition)
}

func ReadFileReturnLines(filename string) []string {
	file, err := os.Open(filename)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	var lines []string
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}
	return lines
}

func (dial *Dial) TurnDial(direction string, steps int) {
	fmt.Println("Turning ", direction, " by ", steps)
	switch direction {
	case "R":
		for range steps {
			dial.Point++
			if dial.Point > dial.upperLimit {
				dial.Point = dial.lowerLimit
			}
			dial.CheckTrigger()

		}
	case "L":
		for range steps {
			dial.Point--
			if dial.Point < dial.lowerLimit {
				dial.Point = dial.upperLimit
			}
			dial.CheckTrigger()
		}
	}
	//dial.CheckTrigger()
}

func (dial *Dial) CheckTrigger() {
	if dial.Point == 0 {
		fmt.Println("Triggered at point ", dial.Point)
		dial.triggeredCondition++
	}
}

// 3629 was too high
