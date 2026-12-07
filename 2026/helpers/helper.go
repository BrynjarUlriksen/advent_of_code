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
