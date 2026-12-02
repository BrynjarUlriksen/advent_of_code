package aoc2024

import (
	"fmt"
	"github.com/BrynjarUlriksen/advent_of_code/2024/helpers"
)

func Day4Part2() {
	text := helpers.LineReader(helpers.Input + "4")
	letterMap := helpers.CreateElementMapFromText(text)

	WordToLocate := "MAS"
	NumberOfWords := 0
	for _, Letter := range letterMap {
		if Letter.Value != "A" {
			fmt.Println("Breaks on ", Letter.Value)
			continue //We only check start of word
		}

		diagonal1 := findMasDiagonalWord1(Letter, letterMap)
		diagonal2 := findMasDiagonalWord2(Letter, letterMap)
		diagonal3 := findMasDiagonalWord3(Letter, letterMap)
		diagonal4 := findMasDiagonalWord4(Letter, letterMap)
		numberOfMas := 0
		if diagonal1 == WordToLocate {
			numberOfMas++
		}
		if diagonal2 == WordToLocate {
			numberOfMas++
		}
		if diagonal3 == WordToLocate {
			numberOfMas++
		}
		if diagonal4 == WordToLocate {
			numberOfMas++
		}
		if numberOfMas == 2 {
			NumberOfWords++
		}
		if numberOfMas > 2 {
			panic("should not happen")
		}

	}
	fmt.Println("Number of ", WordToLocate, ": ", NumberOfWords)
}

func findMasDiagonalWord1(Letter helpers.Element, letterMap map[helpers.Coordinate]helpers.Element) string {
	word := ""
	key1 := helpers.Coordinate{X: Letter.Column - 1, Y: Letter.Row - 1}
	key2 := helpers.Coordinate{X: Letter.Column + 1, Y: Letter.Row + 1}
	word += letterMap[key1].Value
	word += Letter.Value
	word += letterMap[key2].Value

	return word
}
func findMasDiagonalWord2(Letter helpers.Element, letterMap map[helpers.Coordinate]helpers.Element) string {
	word := ""
	key1 := helpers.Coordinate{X: Letter.Column + 1, Y: Letter.Row + 1}
	key2 := helpers.Coordinate{X: Letter.Column - 1, Y: Letter.Row - 1}
	word += letterMap[key1].Value
	word += Letter.Value
	word += letterMap[key2].Value
	return word
}

func findMasDiagonalWord3(Letter helpers.Element, letterMap map[helpers.Coordinate]helpers.Element) string {
	word := ""
	key1 := helpers.Coordinate{X: Letter.Column - 1, Y: Letter.Row + 1}
	key2 := helpers.Coordinate{X: Letter.Column + 1, Y: Letter.Row - 1}
	word += letterMap[key1].Value
	word += Letter.Value
	word += letterMap[key2].Value

	return word
}
func findMasDiagonalWord4(Letter helpers.Element, letterMap map[helpers.Coordinate]helpers.Element) string {
	word := ""
	key1 := helpers.Coordinate{X: Letter.Column + 1, Y: Letter.Row - 1}
	key2 := helpers.Coordinate{X: Letter.Column - 1, Y: Letter.Row + 1}
	word += letterMap[key1].Value
	word += Letter.Value
	word += letterMap[key2].Value
	return word
}
