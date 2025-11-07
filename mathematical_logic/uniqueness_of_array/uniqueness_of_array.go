package main

import (
	"fmt"
)

func UniquenessOfArray(arr []rune) bool {
	m := make(map[rune]int)
	for index, value := range arr {
		_, exists := m[value]
		if exists {
			return false
		} else {
			m[value] = index
		}
	}
	return true
}

func main() {
	arr := []rune{'a', 'b', 'c', 'g', 'f', 'h'}
	fmt.Printf("Unique: %v", UniquenessOfArray(arr))
}
