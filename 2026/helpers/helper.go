package helpers2026

import (
	"sort"
	"strconv"
)

func LinesToInt(lines []string) []int {
	var numbers []int
	for _, line := range lines {
		number, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}
		numbers = append(numbers, number)
	}
	return numbers
}

type KeyValue struct {
	Key   int
	Value int
}

func SortMapOnValue(m map[int]int, ascending bool) []KeyValue {
	var keys []KeyValue
	for key := range m {
		keys = append(keys, KeyValue{Key: key, Value: m[key]})
	}
	sort.Slice(keys, func(i, j int) bool {
		if ascending {
			return keys[i].Value < keys[j].Value
		}
		return keys[i].Value > keys[j].Value
	})
	return keys
}

type Node struct {
	Key      int
	Value    int
	Children []*Node
	parent   *Node
}

func Reverse(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
