package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	currentNumber := []string{"0"}
	line := helpers.ReadFileReturnLines("demoinput.txt")
	lines := strings.Split(line[0], " ")
	moves := []string{}
	for _, input := range lines {
		moves = append(moves, strings.Trim(input, "[]"))
	}
	nodes := traverseNodes(moves, currentNumber)
	var depth2Nodes = []helpers.Node{}
	var depth3Nodes = []helpers.Node{}

	for _, node := range nodes {
		nodeValue := node.Value
		nodedepth2 := traverseNodes(moves, strings.Split(nodeValue, ""))
		depth2Nodes = append(depth2Nodes, nodedepth2...)
	}
	for _, node := range depth2Nodes {
		nodeValue := node.Value
		nodedepth3 := traverseNodes(moves, strings.Split(nodeValue, ""))
		depth3Nodes = append(depth3Nodes, nodedepth3...)
	}

	sum := 0
	hasBeen := map[string]bool{}
	for _, node := range depth3Nodes {
		if !hasBeen[node.Value] {
			fmt.Println("Depth 1 node: ", node.Value)
			num, _ := strconv.Atoi(node.Value)
			sum += num
			hasBeen[node.Value] = true
		}
	}
	fmt.Println("Sum of unique depth 1 nodes: ", sum)

}

func handleButton(input []string, currentNumber []string) []string {
	if len(input) == 1 {
		//Append

		if len(currentNumber) == 1 && currentNumber[0] == "0" {
			currentNumber = []string{}
		}
		return append(currentNumber, input[0])
	} else if input[0] == "*" {
		numString := strings.Join(input[1:], "")
		num, _ := strconv.Atoi(numString)
		numCurrent, _ := strconv.Atoi(strings.Join(currentNumber, ""))
		tot := numCurrent * num
		return []string{strconv.Itoa(tot)}
	} else if input[0] == "/" {
		numString := strings.Join(input[1:], "")
		num, _ := strconv.Atoi(numString)
		numCurrent, _ := strconv.Atoi(strings.Join(currentNumber, ""))
		tot := math.Floor(float64(numCurrent) / float64(num))
		return []string{strconv.Itoa(int(tot))}
	} else if input[1] == "-" {
		num, _ := strconv.Atoi(input[3])
		fmt.Println("input: ", input[0], "num: ", num)

		for i, v := range currentNumber {
			if input[0] == v {
				currentNumber[i] = strconv.Itoa(num)
			}
		}
		return currentNumber

	} else if input[0] == "o" {
		num, _ := strconv.Atoi(strings.Join(currentNumber, ""))
		octalStr := strconv.FormatInt(int64(num), 8)
		return []string{octalStr}

	} else if input[0] == "b" {
		if len(currentNumber) > 1 {
			return currentNumber[:len(currentNumber)-2]
		} else {

			return []string{"0"}
		}
	}
	panic("Unhandled input: " + strings.Join(input, ""))
}

func legalMove(input []string, currentNumber []string) bool {
	if len(input) == 1 {
		return true
	} else if input[0] == "*" || input[0] == "/" {
		if len(currentNumber) == 0 {
			fmt.Println("Illegal move: multiplication or division with empty current number")
			return false
		}
		if input[0] == "/" && strings.Join(currentNumber, "") == "0" {
			fmt.Println("Illegal move: division by zero")
			return false
		}
		return true
	} else if input[1] == "-" {
		if len(currentNumber) == 0 {
			return false
		}
		return true
	} else if input[0] == "o" || input[0] == "b" {
		if len(currentNumber) == 0 {
			return false
		}
		return true
	}
	return false
}

func traverseNodes(moves []string, currentNumber []string) []helpers.Node {
	var nodes = []helpers.Node{}
	for _, move := range moves {
		moveSplit := strings.Split(move, "")
		if legalMove(moveSplit, currentNumber) {
			//fmt.Println("legal move: ", moveSplit, "on", currentNumber)
			currentNumber = handleButton(moveSplit, currentNumber)
			//fmt.Println("currentNumber: ", currentNumber)
			nodes = append(nodes, helpers.Node{Value: strings.Join(currentNumber, ""), Depth: 1})

		} else {
			fmt.Println("illegal move: ", moveSplit, "on", currentNumber)
		}
	}
	return nodes
}
