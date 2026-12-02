package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
	"strings"
)

func Day12() {
	lines := helpers.LineReader(helpers.TestInputF(12))
	mapping := helpers.CreateElementMapFromText(lines)
	regionTypes, regionMap, highestRegion := findRegions(lines, mapping)
	fenceCost := 0
	part2 := true
	for _, regionType := range regionTypes {
		if part2 && regionType.regionIndex == 1 {
			fmt.Println("Calculating for region: ", regionType.regionIndex)
			regionMap := cleanRegionMap(regionMap) // reset all visited nodes per region type
			numberOfSides, regionMap := findSides(regionMap, regionType, len(lines), len(lines[0]), 0)

			// HERE WE MUST CHECK IF ANY ELEMENTS ARE IN CONTACT WITh ANY OTHER ELEMENTS THAT HAVE NOT BEEN VISITED.
			//for all elements of this region that has not been visited.
			for y := 0; y < len(lines); y++ {
				for x := 0; x < len(lines[0]); x++ {
					coor := helpers.Coordinate{X: x, Y: y}
					//Check all neighbours and find out if any are not this region.
					if regionMap[coor].regionIndex == regionType.regionIndex && !regionMap[coor].visitied {
						neighbourCoordinate, possitionOfWall := checkIfNeigboursIsOtherRegion(regionMap, coor)
						if possitionOfWall != -1 {
							//If they are run findsides on said coordinate
							fmt.Println("Found a inner loop: ", neighbourCoordinate, " position: ", possitionOfWall)
							numberOfNewSides, regionMap2 := findSides(regionMap, regionPlotElement{
								element: helpers.Element{
									Coordinate: neighbourCoordinate,
								},
								regionIndex: regionMap[neighbourCoordinate].regionIndex,
							}, len(lines), len(lines[0]), possitionOfWall)
							numberOfSides += numberOfNewSides
							regionMap = regionMap2
						}
					}
				}
			}
			fenceCost += numberOfSides * regionType.plotsize

		} else if !part2 {
			fmt.Println("Calculating for region: ", regionType.regionIndex, ":", highestRegion)
			numberOfFences := buildFences(regionMap, regionType.regionIndex, len(lines), len(lines[0]))
			fenceCost += numberOfFences * regionType.plotsize
			fmt.Println(numberOfFences, regionType.plotsize, fenceCost)
		}
	}
	fmt.Println("Total fenceCost: ", fenceCost)

}

func cleanRegionMap(regionMap map[helpers.Coordinate]regionMapStruct) map[helpers.Coordinate]regionMapStruct {
	m := make(map[helpers.Coordinate]regionMapStruct)
	for coordinates, value := range regionMap {
		m[coordinates] = regionMapStruct{
			regionIndex: value.regionIndex,
			visitied:    false,
		}
	}
	return m
}

func checkIfNeigboursIsOtherRegion(regionMap map[helpers.Coordinate]regionMapStruct, coor helpers.Coordinate) (helpers.Coordinate, int) {
	positions := GetSurrondingPositions(coor)
	currentRegion := regionMap[coor].regionIndex
	for i, v := range positions {
		if regionMap[v].regionIndex != currentRegion {

			return v, switchDirection(switchDirection(i))
		}
	}
	return helpers.Coordinate{X: -1, Y: -1}, -1
}

func findSides(regionMap map[helpers.Coordinate]regionMapStruct, region regionPlotElement, maxy, maxx, startingDirection int) (int, map[helpers.Coordinate]regionMapStruct) {
	//fmt.Println("REGIONMAP BEFORE: ")
	PrintMapRegion(regionMap, maxy, maxx)

	coordinate := region.element.Coordinate
	numberOfSides := 0
	direction := startingDirection
	directions := []string{"north", "east", "south", "west"}
	numberOfSteps := 0
	shouldPrint := false
	if region.regionIndex == 1 {
		shouldPrint = true
	}
	for {
		rIndex := regionMap[coordinate].regionIndex
		regionMap[coordinate] = regionMapStruct{regionIndex: rIndex, visitied: true}

		numberOfSteps++
		surrondingPositions := GetSurrondingPositions(coordinate)
		northPosition := surrondingPositions[0]
		eastPosition := surrondingPositions[1]
		southPosition := surrondingPositions[2]
		westPosition := surrondingPositions[3]
		if shouldPrint {

			fmt.Println("Location: ", coordinate.Y, coordinate.X, " direction: ", directions[direction])
		}
		switch directions[direction] {
		case "north":
			//Ensure we are still following the wall to the left:
			if !isSide(regionMap, westPosition, region.regionIndex) {
				//No side on left. thus we found a new way
				//move direction back
				direction = switchDirectionBackwards(direction)
				numberOfSides++
				coordinate = westPosition

			}

			if isSide(regionMap, northPosition, region.regionIndex) {

				//we are moving north and found a new side in front.
				numberOfSides++
				// we dont altert the coordinate but the dirrection
				direction = switchDirection(direction)
				if shouldPrint {
					fmt.Println(" moving north and found a new side in front. sides: ", numberOfSides, " new direction: ", directions[direction])
				}
			} else {
				// we are moving north but didnt find a side, change coordinate but not direction

				coordinate = northPosition
			}
		case "east":
			//Ensure we are still following the wall to the left:
			if !isSide(regionMap, northPosition, region.regionIndex) {
				//No side on left. thus we found a new way
				//move direction back
				direction = switchDirectionBackwards(direction)
				numberOfSides++
				coordinate = northPosition

			}
			if isSide(regionMap, eastPosition, region.regionIndex) {
				//we are moving east and found a new side in front.
				numberOfSides++
				// we dont altert the coordinate but the dirrection
				direction = switchDirection(direction)
				if shouldPrint {
					fmt.Println(" moving east and found a new side in front. sides: ", numberOfSides, " new direction: ", directions[direction])

				}
			} else {
				// we are moving east but didnt find a side, change coordinate but not direction

				coordinate = eastPosition
			}
		case "south":
			//Ensure we are still following the wall to the left:
			if !isSide(regionMap, eastPosition, region.regionIndex) {
				//No side on left. thus we found a new way
				//move direction back
				direction = switchDirectionBackwards(direction)
				numberOfSides++
				coordinate = eastPosition

			}
			if isSide(regionMap, southPosition, region.regionIndex) {
				//we are moving south and found a new side in front.
				numberOfSides++
				// we dont altert the coordinate but the dirrection

				direction = switchDirection(direction)
				if shouldPrint {
					fmt.Println(" moving south and found a new side in front. sides: ", numberOfSides, " new direction: ", directions[direction])

				}
			} else {
				// we are moving south but didnt find a side, change coordinate but not direction

				coordinate = southPosition
			}
		case "west":
			//Ensure we are still following the wall to the left:
			if !isSide(regionMap, southPosition, region.regionIndex) {
				//No side on left. thus we found a new way
				//move direction back
				direction = switchDirectionBackwards(direction)
				numberOfSides++
				coordinate = southPosition
				if shouldPrint {
					fmt.Println("No side on left. going ")
				}

			}
			if isSide(regionMap, westPosition, region.regionIndex) {
				//we are moving west and found a new side in front.
				numberOfSides++
				// we dont altert the coordinate but the dirrection
				direction = switchDirection(direction)
				if shouldPrint {
					fmt.Println(" moving west and found a new side in front. sides: ", numberOfSides, " new direction: ", directions[direction])

				}
			} else {
				// we are moving west but didnt find a side, change coordinate but not direction

				coordinate = westPosition
			}
		default:
			panic("should never happen")
		}
		//if (direction == startingDirection || direction == startingDirection-2) && coordinate == region.element.Coordinate {
		if (direction == startingDirection || direction == startingDirection-2) && coordinate == region.element.Coordinate {
			//fmt.Println("Back were we started: ")
			//	fmt.Println("REGIONMAP AFTER: ")

			//			PrintMapRegion(regionMap, maxy, maxx)

			break
		}

	}
	fmt.Println("region: ", region.regionIndex, " has ", numberOfSides, " sides after: ", numberOfSteps, " steps")
	return numberOfSides, regionMap
}

func switchDirection(currentDirection int) int {
	return (currentDirection + 1) % 4
}
func switchDirectionBackwards(currentDirection int) int {
	dir := currentDirection - 1
	if dir < 0 {
		dir += 4
	}
	return dir
}

func isSide(regionMap map[helpers.Coordinate]regionMapStruct, coordinate helpers.Coordinate, regionIndex int) bool {
	return regionMap[coordinate].regionIndex != regionIndex
}

func GetSurrondingPositions(position helpers.Coordinate) []helpers.Coordinate {
	var positions []helpers.Coordinate

	north := helpers.Coordinate{X: position.X, Y: position.Y - 1}
	east := helpers.Coordinate{X: position.X + 1, Y: position.Y}
	south := helpers.Coordinate{X: position.X, Y: position.Y + 1}
	west := helpers.Coordinate{X: position.X - 1, Y: position.Y}
	positions = append(positions, north)
	positions = append(positions, east)
	positions = append(positions, south)
	positions = append(positions, west)
	return positions
}

func isInSameRegion(regionMap map[helpers.Coordinate]int, region regionPlotElement, coordinateToCheck helpers.Coordinate) bool {
	return regionMap[coordinateToCheck] == region.regionIndex
}

type regionElement struct {
	coordinate     helpers.Coordinate
	numberOfFences int
}
type regionPlotElement struct {
	element     helpers.Element
	plotsize    int
	regionIndex int
}

func PrintMapInt(m map[helpers.Coordinate]int, maxy, maxx int) {
	for y := 0; y < maxy; y++ {
		for x := 0; x < maxx; x++ {
			c := helpers.Coordinate{X: x, Y: y}
			fmt.Print(m[c])
		}
		fmt.Println()
	}
	fmt.Println()

}

func PrintMapRegion(m map[helpers.Coordinate]regionMapStruct, maxy, maxx int) {
	fmt.Println("Region index map: ")
	for y := 0; y < maxy; y++ {
		for x := 0; x < maxx; x++ {
			c := helpers.Coordinate{X: x, Y: y}
			fmt.Print(m[c].regionIndex)
		}
		fmt.Println()
	}
	fmt.Println()
	fmt.Println("Visited Map: ")
	for y := 0; y < maxy; y++ {
		for x := 0; x < maxx; x++ {
			c := helpers.Coordinate{X: x, Y: y}
			if m[c].visitied {
				fmt.Print(1)
			} else {
				fmt.Print(0)
			}

		}
		fmt.Println()
	}
	fmt.Println()

}

func buildFences(regionMap map[helpers.Coordinate]regionMapStruct, thisregion, maxy, maxx int) int {
	regionElements := []regionElement{}
	fencemap := make(map[helpers.Coordinate]int)
	for x := 0; x <= maxx; x++ {
		for y := 0; y <= maxy; y++ {
			cor := helpers.Coordinate{X: x, Y: y}
			if regionMap[cor].regionIndex == thisregion {
				e := buildFence(cor, regionMap)
				regionElements = append(regionElements, e)
				fencemap[e.coordinate] = e.numberOfFences
			}
		}
	}

	numberOfFences := 0
	for _, regionElement := range regionElements {
		numberOfFences += regionElement.numberOfFences
	}
	PrintMapInt(fencemap, maxy, maxx)
	return numberOfFences
}

func buildFence(position helpers.Coordinate, regionMap map[helpers.Coordinate]regionMapStruct) regionElement {
	var positions []helpers.Coordinate

	west := helpers.Coordinate{X: position.X - 1, Y: position.Y}
	east := helpers.Coordinate{X: position.X + 1, Y: position.Y}
	north := helpers.Coordinate{X: position.X, Y: position.Y - 1}
	south := helpers.Coordinate{X: position.X, Y: position.Y + 1}
	positions = append(positions, west)
	positions = append(positions, east)
	positions = append(positions, north)
	positions = append(positions, south)

	regionElement := regionElement{coordinate: position, numberOfFences: 0}
	for _, positionElement := range positions {

		fmt.Println("Position: ", position.Y, position.X, " Checking: ", positionElement.Y, positionElement.X)
		fmt.Println("Region: ", regionMap[position], ", regionToCheck: ", regionMap[positionElement])
		if regionMap[positionElement].regionIndex != regionMap[position].regionIndex {
			if positionElement == west {
				fmt.Println("building fence west of ", position)
			}
			if positionElement == east {
				fmt.Println("building fence east of ", position)
			}
			if positionElement == north {
				fmt.Println("building fence north of ", position)
			}
			if positionElement == south {
				fmt.Println("building fence south of ", position)
			}
			regionElement.numberOfFences++
		}
	}
	return regionElement
}

type regionMapStruct struct {
	regionIndex int
	visitied    bool
}

func findRegions(lines []string, mapping map[helpers.Coordinate]helpers.Element) ([]regionPlotElement, map[helpers.Coordinate]regionMapStruct, int) {
	elements := []regionPlotElement{}
	m := make(map[helpers.Coordinate]bool)
	regionMap := make(map[helpers.Coordinate]regionMapStruct)
	regionIndex := 1
	for y, line := range lines {
		splittedLine := strings.Split(line, "")
		for x, e := range splittedLine {
			coor := helpers.Coordinate{X: x, Y: y}
			_, ok := m[coor]
			if !ok {
				element := helpers.Element{Coordinate: coor, Value: e}
				m[coor] = true
				isVisited, regionMapNew, plotsize := traverseMapDay12(element, mapping, m, regionMap, regionIndex)
				elements = append(elements, regionPlotElement{element: element, plotsize: plotsize + 1, regionIndex: regionIndex})
				m = isVisited
				for c, v := range regionMapNew {
					if v.regionIndex == regionIndex {
						regionMap[c] = v
					}
				}
				regionMap[coor] = regionMapStruct{regionIndex: regionIndex, visitied: false}
				regionIndex++
			}
		}

	}
	return elements, regionMap, regionIndex - 1
}

func traverseMapDay12(position helpers.Element, elementMap map[helpers.Coordinate]helpers.Element, isVisited map[helpers.Coordinate]bool, regionMap map[helpers.Coordinate]regionMapStruct, regionIndex int) (map[helpers.Coordinate]bool, map[helpers.Coordinate]regionMapStruct, int) {

	var positions []helpers.Element
	plotsize := 0
	noNeighbours := true
	west := elementMap[helpers.Coordinate{X: position.Coordinate.X - 1, Y: position.Coordinate.Y}]
	east := elementMap[helpers.Coordinate{X: position.Coordinate.X + 1, Y: position.Coordinate.Y}]
	north := elementMap[helpers.Coordinate{X: position.Coordinate.X, Y: position.Coordinate.Y - 1}]
	south := elementMap[helpers.Coordinate{X: position.Coordinate.X, Y: position.Coordinate.Y + 1}]
	positions = append(positions, west)
	positions = append(positions, east)
	positions = append(positions, north)
	positions = append(positions, south)

	for _, positionElement := range positions {
		if !isVisited[positionElement.Coordinate] && positionElement.Value == position.Value {
			noNeighbours = false
			plotsize++
			//fmt.Println("found a new ", positionElement.Value)
			//regions = append(regions, positionElement)
			isVisited[positionElement.Coordinate] = true
			regionMap[positionElement.Coordinate] = regionMapStruct{regionIndex: regionIndex, visitied: false}

			newPlotsizes := 0
			isVisited, regionMap, newPlotsizes = traverseMapDay12(positionElement, elementMap, isVisited, regionMap, regionIndex)
			//regions = append(regions, newRegions...)

			plotsize += newPlotsizes

		}
	}
	if noNeighbours {
		regionMap[position.Coordinate] = regionMapStruct{regionIndex: regionIndex, visitied: false}
	}
	return isVisited, regionMap, plotsize

}
