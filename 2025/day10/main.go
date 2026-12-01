package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	answer := Executepart2()
	fmt.Println("Answer part 2: ", answer)

	machines := helpers.ReadFileReturnLines("data.txt")
	sum := 0
	percentageCompleted := 0
	totalMachines := len(machines)
	fmt.Println("Total machines to process: ", totalMachines)
	for _, machine := range machines {
		steps := processMachinePart2(machine)
		sum += steps
		percentageCompleted++
		fmt.Println("Machine processed in ", steps, " steps")
		fmt.Printf("Completed %d out of %d machines (%.2f%%)\n", percentageCompleted, totalMachines, (float64(percentageCompleted)/float64(totalMachines))*100)

	}
	fmt.Println("Sum of steps: ", sum)
}

func processMachinePart2(machine string) int {
	splitjoltage := strings.Split(machine, "{")
	joltage := "{" + splitjoltage[1]
	joltage = strings.Trim(joltage, "{}")
	joltage = strings.TrimSpace(joltage)
	endJoltageAsIntArray := helpers.StringLineToNumberArray(joltage, ",")

	buttons := strings.Split(strings.Split(splitjoltage[0], "]")[1], " ")
	washedButtons := []string{}
	for _, button := range buttons {
		if button != "" {
			button = strings.Trim(button, "()")
			washedButtons = append(washedButtons, button)
		}
	}
	buttons = washedButtons
	//fmt.Println("Joltage: ", joltage)
	//fmt.Println("EndState: ", endState)
	//fmt.Println("Buttons: ", buttons)
	numberOfSteps := 1
	//treeRoot := &tree{state: endState}

	var currentJoltages [][]int

	currentJoltages = append(currentJoltages, startButtonPart2(endJoltageAsIntArray))
	var nextJoltages [][]int
	//fmt.Println("StartJoltage: ", currentJoltages)
	for {
		solved := false
		for _, joltage := range currentJoltages {
			for _, button := range buttons {
				newJoltage, valid, solved1 := pressButtonPart2(joltage, button, endJoltageAsIntArray)
				if solved1 {
					solved = true
					break
				}
				if valid {
					nextJoltages = append(nextJoltages, newJoltage)
				}
			}
			if solved {
				break
			}
		} //	treeRoot.addLevelToTree(buttons, numberOfSteps)

		//fmt.Println(nextJoltages)
		if solved {
			break
		}
		//fmt.Println("Step ", numberOfSteps, " complete")
		//fmt.Println("NumberOfStates", len(nextJoltages))
		numberOfSteps++
		currentJoltages = nextJoltages
		nextJoltages = [][]int{}

	}

	return numberOfSteps
}

func startButtonPart2(joltageAsIntArray []int) (startJoltage []int) {
	startJoltage = make([]int, len(joltageAsIntArray))
	for i := range startJoltage {
		startJoltage[i] = 0
	}
	return startJoltage
}

func pressButtonPart2(currentJoltage []int, buttonPressed string, finalJoltage []int) (newJoltage []int, valid bool, solved bool) {
	buttonSplitted := strings.Split(buttonPressed, ",")
	newJoltage = make([]int, len(currentJoltage))
	copy(newJoltage, currentJoltage)

	//fmt.Println("Pressing button: ", buttonPressed, " on state: ", newJoltage)
	valid = true
	solved = true
	for _, button := range buttonSplitted {
		number, err := strconv.Atoi(button)
		if err != nil {
			panic(err)
		}
		newJoltage[number] = newJoltage[number] + 1
		if newJoltage[number] > finalJoltage[number] {
			return nil, false, false

		}

	}
	for i := range newJoltage {
		if newJoltage[i] != finalJoltage[i] {
			solved = false
		}
	}

	if solved {
		//fmt.Println("Solved joltage after pressing button ", buttonPressed, ": ", newJoltage, " wanted: ", finalJoltage)
		return newJoltage, valid, solved

	}
	return newJoltage, valid, solved
}

func startButtonPart1(endState string) string {
	startState := strings.Repeat(".", len(endState))
	return startState
}

func processMachinePart1(machine string) int {
	splitjoltage := strings.Split(machine, "{")
	joltage := "{" + splitjoltage[1]
	_ = joltage
	endState := strings.Split(machine, "]")[0]
	endState = strings.Split(endState, "[")[1]
	_ = endState
	buttons := strings.Split(strings.Split(splitjoltage[0], "]")[1], " ")
	washedButtons := []string{}
	for _, button := range buttons {
		if button != "" {
			button = strings.Trim(button, "()")
			washedButtons = append(washedButtons, button)
		}
	}
	buttons = washedButtons
	//fmt.Println("Joltage: ", joltage)
	//fmt.Println("EndState: ", endState)
	//fmt.Println("Buttons: ", buttons)
	numberOfSteps := 1
	//treeRoot := &tree{state: endState}

	var currentStates []string
	currentStates = append(currentStates, startButton(endState))
	var nextStates []string
	for {
		solved := false
		for _, state := range currentStates {
			for _, button := range buttons {
				newState := pressButton(state, button)
				if newState == endState {
					solved = true
					break
				}
				nextStates = append(nextStates, newState)
			}
		} //	treeRoot.addLevelToTree(buttons, numberOfSteps)

		if solved {
			break
		}
		numberOfSteps++
		currentStates = nextStates
		nextStates = []string{}
	}

	return numberOfSteps

}

func startButton(endState string) string {
	//fmt.Println("ENDSTATE: ", endState)
	startState := strings.Repeat(".", len(endState))
	//fmt.Println("STARTSTATE: ", startState)
	return startState
}

func (t *tree) addLevelToTree(buttons []string, numberOfSteps int) {
	if numberOfSteps == 0 {
		return
	}
	for _, child := range t.children {
		child.addLevelToTree(buttons, numberOfSteps-1)
	}
	if len(t.children) == 0 {
		for _, button := range buttons {
			newState := pressButton(t.state, button)
			t.addChild(newState)
		}
	}
}

func pressButton(currentState, buttonPressed string) (newstate string) {
	buttonSplitted := strings.Split(buttonPressed, ",")
	stateSplitted := strings.Split(currentState, "")
	//fmt.Println("Pressing button: ", buttonPressed, " on state: ", currentState)
	for _, button := range buttonSplitted {
		number, err := strconv.Atoi(button)
		if err != nil {
			panic(err)
		}
		if stateSplitted[number] == "." {
			stateSplitted[number] = "#"
		} else {
			stateSplitted[number] = "."
		}
	}
	return strings.Join(stateSplitted, "")
}

type tree struct {
	state    string
	children []*tree
}

func (t *tree) addChild(value string) *tree {
	newTree := &tree{state: value}
	t.children = append(t.children, newTree)
	return newTree
}

func (t *tree) printTree(level int) {
	prefix := strings.Repeat("  ", level)
	fmt.Println(prefix + t.state)
	for _, child := range t.children {
		child.printTree(level + 1)
	}
}
