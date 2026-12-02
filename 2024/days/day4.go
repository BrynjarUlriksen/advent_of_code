package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
)

func Day4() {
	text := helpers.LineReader(helpers.Input + "4")
	letterMap := helpers.CreateElementMapFromText(text)

	WordToLocate := "XMAS"
	NumberOfWords := 0
	for _, Letter := range letterMap {
		if Letter.Value != "X" {
			fmt.Println("Breaks on ", Letter.Value)
			continue //We only check start of word
		}
		horizontal := findHorizontalWord(Letter, letterMap)
		backwardshorizontal := findBackwardsHorizontalWord(Letter, letterMap)
		vertical := findVerticalWord(Letter, letterMap)
		backwardsvertical := findBackwardsVerticalWord(Letter, letterMap)
		diagonal1 := findDiagonalWord1(Letter, letterMap)
		diagonal2 := findDiagonalWord2(Letter, letterMap)
		diagonal3 := findDiagonalWord3(Letter, letterMap)
		diagonal4 := findDiagonalWord4(Letter, letterMap)
		fmt.Println(Letter, horizontal)

		if horizontal == WordToLocate {
			NumberOfWords++
		}
		if backwardshorizontal == WordToLocate {
			NumberOfWords++
		}

		if vertical == WordToLocate {
			NumberOfWords++
		}
		if backwardsvertical == WordToLocate {
			NumberOfWords++
		}

		if diagonal1 == WordToLocate {
			NumberOfWords++
		}
		if diagonal2 == WordToLocate {
			NumberOfWords++
		}
		if diagonal3 == WordToLocate {
			NumberOfWords++
		}
		if diagonal4 == WordToLocate {
			NumberOfWords++
		}

	}
	fmt.Println("Number of xmas: ", NumberOfWords)
}

func findHorizontalWord(Letter helpers.Element, letterMap map[helpers.Coordinate]helpers.Element) string {
	word := "" + Letter.Value
	key1 := helpers.Coordinate{X: Letter.Column + 1, Y: Letter.Row}
	key2 := helpers.Coordinate{X: Letter.Column + 2, Y: Letter.Row}
	key3 := helpers.Coordinate{X: Letter.Column + 3, Y: Letter.Row}
	word += letterMap[key1].Value
	word += letterMap[key2].Value
	word += letterMap[key3].Value
	return word
}
func findBackwardsHorizontalWord(Letter helpers.Element, letterMap map[helpers.Coordinate]helpers.Element) string {
	word := "" + Letter.Value
	key1 := helpers.Coordinate{X: Letter.Column - 1, Y: Letter.Row}
	key2 := helpers.Coordinate{X: Letter.Column - 2, Y: Letter.Row}
	key3 := helpers.Coordinate{X: Letter.Column - 3, Y: Letter.Row}
	word += letterMap[key1].Value
	word += letterMap[key2].Value
	word += letterMap[key3].Value
	return word
}

func findVerticalWord(Letter helpers.Element, letterMap map[helpers.Coordinate]helpers.Element) string {
	word := "" + Letter.Value
	key1 := helpers.Coordinate{X: Letter.Column, Y: Letter.Row + 1}
	key2 := helpers.Coordinate{X: Letter.Column, Y: Letter.Row + 2}
	key3 := helpers.Coordinate{X: Letter.Column, Y: Letter.Row + 3}
	word += letterMap[key1].Value
	word += letterMap[key2].Value
	word += letterMap[key3].Value
	return word
}
func findBackwardsVerticalWord(Letter helpers.Element, letterMap map[helpers.Coordinate]helpers.Element) string {
	word := "" + Letter.Value
	key1 := helpers.Coordinate{X: Letter.Column, Y: Letter.Row - 1}
	key2 := helpers.Coordinate{X: Letter.Column, Y: Letter.Row - 2}
	key3 := helpers.Coordinate{X: Letter.Column, Y: Letter.Row - 3}
	word += letterMap[key1].Value
	word += letterMap[key2].Value
	word += letterMap[key3].Value
	return word
}

func findDiagonalWord1(Letter helpers.Element, letterMap map[helpers.Coordinate]helpers.Element) string {
	word := "" + Letter.Value
	key1 := helpers.Coordinate{X: Letter.Column + 1, Y: Letter.Row + 1}
	key2 := helpers.Coordinate{X: Letter.Column + 2, Y: Letter.Row + 2}
	key3 := helpers.Coordinate{X: Letter.Column + 3, Y: Letter.Row + 3}
	word += letterMap[key1].Value
	word += letterMap[key2].Value
	word += letterMap[key3].Value
	return word
}
func findDiagonalWord2(Letter helpers.Element, letterMap map[helpers.Coordinate]helpers.Element) string {
	word := "" + Letter.Value
	key1 := helpers.Coordinate{X: Letter.Column - 1, Y: Letter.Row - 1}
	key2 := helpers.Coordinate{X: Letter.Column - 2, Y: Letter.Row - 2}
	key3 := helpers.Coordinate{X: Letter.Column - 3, Y: Letter.Row - 3}
	word += letterMap[key1].Value
	word += letterMap[key2].Value
	word += letterMap[key3].Value
	return word
}

func findDiagonalWord3(Letter helpers.Element, letterMap map[helpers.Coordinate]helpers.Element) string {
	word := "" + Letter.Value
	key1 := helpers.Coordinate{X: Letter.Column - 1, Y: Letter.Row + 1}
	key2 := helpers.Coordinate{X: Letter.Column - 2, Y: Letter.Row + 2}
	key3 := helpers.Coordinate{X: Letter.Column - 3, Y: Letter.Row + 3}
	word += letterMap[key1].Value
	word += letterMap[key2].Value
	word += letterMap[key3].Value
	return word
}
func findDiagonalWord4(Letter helpers.Element, letterMap map[helpers.Coordinate]helpers.Element) string {
	word := "" + Letter.Value
	key1 := helpers.Coordinate{X: Letter.Column + 1, Y: Letter.Row - 1}
	key2 := helpers.Coordinate{X: Letter.Column + 2, Y: Letter.Row - 2}
	key3 := helpers.Coordinate{X: Letter.Column + 3, Y: Letter.Row - 3}
	word += letterMap[key1].Value
	word += letterMap[key2].Value
	word += letterMap[key3].Value
	return word
}
