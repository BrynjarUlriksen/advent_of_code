package main

import (
	"fmt"
	"strconv"
	"strings"

	helpers2026 "github.com/BrynjarUlriksen/advent_of_code/2026/helpers"
	"github.com/BrynjarUlriksen/advent_of_code/helpers"
)

func main() {
	lines := helpers.ReadFileReturnLines("input.txt")
	passwordStart, _ := strconv.Atoi(strings.Split(lines[1], " ")[2])
	passwordLength, _ := strconv.Atoi(strings.Split(lines[2], " ")[2])
	seed := strings.Split(lines[0], " ")[1]
	//part 2
	//passwordStart += 100000000000000
	fmt.Println(seed, passwordStart, passwordLength)
	passwordTotal := passwordStart + passwordLength
	N := 1
	TotalSeed := seed
	part1(TotalSeed, passwordStart, passwordTotal, N)
	//for {
	//	if N >= passwordTotal {
	//		break
	//	}
	//
	//	seedSubset := TotalSeed[:N]
	//	fmt.Println("seedSubset: ", seedSubset)
	//	reversed := helpers2026.Reverse(seedSubset)
	//	fmt.Println("reversed: ", reversed)
	//	TotalSeed += reversed
	//	TotalSeed = TotalSeed[N-1:]
	//	//fmt.Println("TotalSeed: ", TotalSeed)
	//	N++
	//}
	//fmt.Println(TotalSeed)
	//fmt.Println(TotalSeed[passwordStart-1 : passwordTotal-1])

}

func part1(TotalSeed string, passwordStart, passwordTotal, N int) {
	for {
		if len(TotalSeed) >= passwordTotal {
			break
		}
		seedSubset := TotalSeed[N-1 : N+N-1]
		reversed := helpers2026.Reverse(seedSubset)
		//fmt.Println("reversed: ", reversed)
		TotalSeed += reversed
		//fmt.Println("TotalSeed: ", TotalSeed)
		N++

	}
	//fmt.Println(TotalSeed)
	fmt.Println(TotalSeed[passwordStart-1 : passwordTotal-1])
}
