package main

import (
	"fmt"
	"strings"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	data := helpers.ReadFileReturnLines("data.txt")
	mapOfNodes := make(map[string]*helpers.Node)
	endNodes := []*helpers.Node{}
	for _, line := range data {
		lineSplitted := strings.Split(line, ":")
		key := lineSplitted[0]
		children := strings.Fields(lineSplitted[1])
		if _, exists := mapOfNodes[key]; exists {
			node := mapOfNodes[key]
			// verify we have all children nodes
			for _, child := range children {

				if _, childExists := mapOfNodes[child]; !childExists {
					childNode := &helpers.Node{
						Value:    child,
						Children: []*helpers.Node{},
						//Parents:  []*helpers.Node{node},
					}
					mapOfNodes[child] = childNode
					node.Children = append(node.Children, childNode)
					// if child == "out" {
					// 	endNodes = append(endNodes, childNode)
					// }

				} else {
					childNode := mapOfNodes[child]
					node.Children = append(node.Children, childNode)
					//childNode.Parents = append(childNode.Parents, node)

				}
			}
			continue
		}
		node := &helpers.Node{
			Value:    key,
			Children: []*helpers.Node{},
			//Parents:  []*helpers.Node{},
		}
		for _, child := range children {
			childNode, exists := mapOfNodes[child]
			if !exists {
				childNode = &helpers.Node{
					Value:    child,
					Children: []*helpers.Node{},
					//Parents:  []*helpers.Node{node},
				}
				mapOfNodes[child] = childNode
				// if child == "out" {
				// 	endNodes = append(endNodes, childNode)
				// }
			}
			node.Children = append(node.Children, childNode)
		}
		mapOfNodes[key] = node

	}
	node := mapOfNodes["svr"]
	stupidMap := make(map[inputs]int)

	//node.PrintGraphFromNode()
	mapOfVisited := make(map[string]nodeInfo)
	numberOfOuts := TraverseTreePart2(node, stupidMap, false, false)

	fmt.Println("len of endnodes:", len(endNodes))

	for key, v := range mapOfVisited {
		fmt.Println("node:", key)
		fmt.Println("has paths to out/fft/dac:")
		fmt.Println(v.pathsWithOut, v.pathsWithDAC, v.pathsWithDAC)
	}
	//numberOfOuts := TraverseTreeInReverse(endNodes[0], 0)
	//numberOfOuts := TraverseTreePart1(node, 0)
	println("Total numberOfOuts:", numberOfOuts)
}

type nodeInfo struct {
	visited      bool
	pathsWithFFT int
	pathsWithDAC int
	pathsWithOut int
}

//	func TraverseTreeInReverse(n *helpers.Node, found int) int {
//		//fmt.Println("traversing node: ", n.Value)
//		//step++
//		if n.Value == "you" {
//			return 1
//		}
//		sum := 0
//		for _, parent := range n.Parents {
//			sum += TraverseTreeInReverse(parent, found)
//		}
//		return sum
//	}
type inputs struct {
	nodeValue         string
	hasBeenThroughFFT bool
	hasBeenThroughDAC bool
}

func TraverseTreePart2(n *helpers.Node, stupidMap map[inputs]int, hasBeenThroughFFT, hasBeenThroughDAC bool) int {
	//fmt.Println("traversing node: ", n.Value)

	if n.Value == "out" && hasBeenThroughFFT && hasBeenThroughDAC {
		return 1
	}
	if n.Value == "fft" {
		hasBeenThroughFFT = true
	}
	if n.Value == "dac" {
		hasBeenThroughDAC = true
	}

	sumOuts := 0
	for _, child := range n.Children {
		if sum, ok := stupidMap[inputs{nodeValue: child.Value, hasBeenThroughFFT: hasBeenThroughFFT, hasBeenThroughDAC: hasBeenThroughDAC}]; ok {
			sumOuts += sum
			continue
		}
		sum := TraverseTreePart2(child, stupidMap, hasBeenThroughFFT, hasBeenThroughDAC)
		stupidMap[inputs{nodeValue: child.Value, hasBeenThroughFFT: hasBeenThroughFFT, hasBeenThroughDAC: hasBeenThroughDAC}] = sum
		sumOuts += sum
	}

	return sumOuts
}

func TraverseTreePart1(n *helpers.Node, found int) int {
	//fmt.Println("traversing node: ", n.Value)
	//step++
	if n.Value == "out" {
		return 1
	}
	sum := 0
	for _, child := range n.Children {
		sum += TraverseTreePart1(child, found)
	}
	return sum
}
