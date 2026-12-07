package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	lines := helpers.ReadFileReturnLines("input.txt")

	at := make(map[string]string)
	from := make(map[string][]string)
	between := make(map[string][]string)
	for _, line := range lines {
		parts := strings.Split(line, " ")
		subject := parts[0]
		category := parts[2]
		switch category {
		case "at":
			at[subject] = parts[3]
		case "between":
			between[subject] = append(between[subject], parts[3], parts[5])
		default:
			if parts[3] != "from" {
				fmt.Println("WHAT: ", parts[3])
				panic("Unexpected format")
			}
			from[subject] = append(from[subject], parts[2], parts[4])
		}
	}
	coordinatesMap := make(map[string]helpers.Point2D)
	for location, coordinates := range at {
		coordinate := strings.Split(coordinates, ",")
		x, _ := strconv.Atoi(coordinate[0])
		y, _ := strconv.Atoi(coordinate[1])
		coordinatesMap[location] = helpers.Point2D{X: x, Y: y}
	}

	for {
		processed := 0
		if value, ok := coordinatesMap["SHOVEL"]; ok {
			fmt.Println("SHOVEL COORDINATE:", value)
			// if we know the shovel coordinate, we can stop searching
			break
		}

		// Process  from
		for thisLocation, fromAndLocation := range from {
			if _, ok := coordinatesMap[thisLocation]; ok {
				// if we know the location already dont process it again
				continue
			}
			if _, ok := coordinatesMap[fromAndLocation[1]]; !ok {
				// if we don't know the coordinates of the "from" location, skip this iteration
				continue
			}
			from := fromAndLocation[0]
			location := coordinatesMap[fromAndLocation[1]]
			fromXandY := strings.Split(from, ",")
			fromX, _ := strconv.Atoi(fromXandY[0])
			fromY, _ := strconv.Atoi(fromXandY[1])

			coordinatesMap[thisLocation] = helpers.Point2D{X: location.X + fromX, Y: location.Y + fromY}

			//			fmt.Println("Processed from for location:", thisLocation)
			processed++

		}
		// Process between
		for thisLocation, betweenAndLocation := range between {
			if _, ok := coordinatesMap[thisLocation]; ok {
				// if we know the location already dont process it again
				continue
			}
			if _, ok := coordinatesMap[betweenAndLocation[0]]; !ok {
				// if we don't know the coordinates of the "between" locations, skip this iteration
				continue
			}
			if _, ok := coordinatesMap[betweenAndLocation[1]]; !ok {
				continue
			}
			val1 := coordinatesMap[betweenAndLocation[0]]
			val2 := coordinatesMap[betweenAndLocation[1]]
			coordinatesMap[thisLocation] = helpers.Point2D{
				X: (val1.X + val2.X) / 2,
				Y: (val1.Y + val2.Y) / 2,
			}
			//fmt.Println("Processed between for location:", thisLocation)
			processed++
		}
		//fmt.Println("processed: ", processed)
		if processed == 0 {
			// if no new coordinates were processed in this iteration, break to avoid infinite loop
			break
		}
	}

}
