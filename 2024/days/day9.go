package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
	"strconv"
	"strings"
	"time"
)

func Day9() {
	start := time.Now()
	line := helpers.LineReader(helpers.InputF(9))[0]
	lineSplitted := strings.Split(line, "")
	fmt.Println(lineSplitted)
	disk := generateDisk(lineSplitted)
	disk = reformatDisk(disk)
	calculateCheckSum(disk)
	fmt.Printf("run time: %v\n", time.Since(start))

}

func reformatDiskV3(disk []string) []string {

	visitedFile := make(map[string]bool)
	for i := len(disk) - 1; i >= 0; i-- {
		if i%100 == 0 {
			fmt.Println((i/len(disk))*10000, "% complete", i, ":", len(disk))
		}
		if disk[i] == "." || visitedFile[disk[i]] {
			continue
		}
		fileSize := 1
		currentFile := disk[i]
		for j := i - 1; j >= 0; j-- {
			if disk[j] == currentFile {
				fileSize++
			} else {
				break
			}
		}
		//fmt.Println("file to transfer: ", disk[i], " Size: ", fileSize)
		//fmt.Println("freeElementIndexes", freeElementIndexes)
		visitedFile[disk[i]] = true
		totalFreeSpace := 0

		var placeToInsertFile int
		foundPlace := false
		for x := 0; x < len(disk); x++ {
			if x > i {
				break
			}
			if foundPlace {
				//fmt.Println("herro")
				break
			}
			if disk[x] == "." {

				for j := x; j < len(disk)-1; j++ {
					if totalFreeSpace == fileSize && x < i {
						placeToInsertFile = x
						//fmt.Println("Avaiable space at: ", placeToInsertFile, " free space used: ", totalFreeSpace)
						foundPlace = true
						break

					} else {
						if disk[j] == "." {
							totalFreeSpace++
						} else {
							totalFreeSpace = 0
							break
						}
					}
				}
			}
		}

		if !foundPlace {
			//fmt.Println("No space: ", currentFile)
			continue
		}
		c := 0
		if placeToInsertFile <= i-fileSize {
			for k := placeToInsertFile; k < placeToInsertFile+fileSize; k++ {
				//fmt.Println("inserting: ", currentFile, " into: ", k)
				disk[k] = currentFile

				disk[i-c] = "."
				c++

			}
			//fmt.Println(disk)

		} else {
			break
		}
	}
	//fmt.Println(disk)

	return disk

}

func calculateCheckSum(disk []string) {
	sum := 0
	for i, v := range disk {
		if v != "." {
			number, err := strconv.Atoi(v)
			helpers.Error(err)
			sum += i * number
		}
	}
	fmt.Println(sum)
}

func reformatDiskV2(disk []string) []string {
	fmt.Println(disk)
	var freeElementIndexes []int

	for i, v := range disk {
		if v == "." {
			freeElementIndexes = append(freeElementIndexes, i)
		}
	}

	visitedFile := make(map[string]bool)
	for i := len(disk) - 1; i >= 0; i-- {
		if disk[i] == "." || visitedFile[disk[i]] {
			continue
		}
		fileSize := 1
		currentFile := disk[i]
		for j := i - 1; j >= 0; j-- {
			if disk[j] == currentFile {
				fileSize++
			} else {
				break
			}
		}
		//fmt.Println("file to transfer: ", disk[i], " Size: ", fileSize)
		//fmt.Println("freeElementIndexes", freeElementIndexes)

		totalFreeSpace := 0

		var placeToInsertFile int

		visitedFile[disk[i]] = true

		for freeSpaceIndex, freeSpaceDiskIndex := range freeElementIndexes {
			if totalFreeSpace == 0 {
				totalFreeSpace = 1
			}

			if totalFreeSpace == fileSize {

				placeToInsertFile = freeSpaceDiskIndex - totalFreeSpace + 1
				//fmt.Println("found space: ", placeToInsertFile, totalFreeSpace)

				break
			}

			if freeSpaceIndex+1 == len(freeElementIndexes) {
				break
			}
			nextElement := freeElementIndexes[freeSpaceIndex+1]
			//fmt.Println("If ", nextElement, " == ", freeSpaceDiskIndex+1)
			if nextElement == freeSpaceDiskIndex+1 {

				totalFreeSpace++

			} else {
				totalFreeSpace = 0
				continue
			}
		}
		if totalFreeSpace < fileSize {
			fmt.Println("No available space for ", currentFile, " with size: ", fileSize)
			continue
		}

		//fmt.Println("Avaiable space at: ", placeToInsertFile, " free space used: ", totalFreeSpace)
		c := 0
		if placeToInsertFile <= i-fileSize {
			for k := placeToInsertFile; k < placeToInsertFile+fileSize; k++ {
				//fmt.Println("inserting: ", currentFile, " into: ", k)
				disk[k] = currentFile

				disk[i-c] = "."
				c++

			}
			var leftSide []int
			var rightSide []int
			for i, element := range freeElementIndexes {
				if element == placeToInsertFile {
					leftSide = append(leftSide, freeElementIndexes[:i]...)
					rightSide = append(rightSide, freeElementIndexes[i+totalFreeSpace:]...)
				}
			}

			//	fmt.Println("deleting space from freeelement")
			//	fmt.Println("old element: ", freeElementIndexes)
			//	fmt.Println("leftside: ", leftSide)
			//	fmt.Println("rightside: ", rightSide)
			freeElementIndexes = append(leftSide, rightSide...)
			//fmt.Println(disk)

			//fmt.Println("free element index: ", freeElementIndexes)
		} else {
			break
		}
	}
	//fmt.Println(disk)

	return disk
}

func reformatDisk(disk []string) []string {
	//fmt.Println(disk)
	var freeElementIndexes []int

	for i, v := range disk {
		if v == "." {
			freeElementIndexes = append(freeElementIndexes, i)
		}
	}

	for i := len(disk) - 1; i >= 0; i-- {
		nextFreeSpace := freeElementIndexes[0]
		if disk[i] == "." {
			continue
		}
		if nextFreeSpace < i {
			disk[nextFreeSpace] = disk[i]
			disk[i] = "."
			freeElementIndexes = freeElementIndexes[1:]
		} else {
			break
		}
		//fmt.Println(disk)
	}
	return disk
}

func generateDisk(lineSplitted []string) []string {
	var disk []string
	id := 0
	for i := 0; i < len(lineSplitted); i = i + 2 {
		fileNumber, err := strconv.Atoi(lineSplitted[i])
		helpers.Error(err)

		idAsString := strconv.Itoa(id)
		for j := 0; j < fileNumber; j++ {
			disk = append(disk, idAsString)
		}
		if i+1 == len(lineSplitted) {
			continue
		}
		freespace, err := strconv.Atoi(lineSplitted[i+1])
		helpers.Error(err)
		for j := 0; j < freespace; j++ {
			disk = append(disk, ".")
		}
		id++
	}
	return disk

}
