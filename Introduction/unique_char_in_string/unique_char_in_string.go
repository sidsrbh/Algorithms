package main

import "fmt"

func UniqueCharInArray(word string) int {
	charMap := make(map[rune]int)
	for _, value := range word {
		_, exists := charMap[value]
		if exists {
			charMap[value] = charMap[value] + 1
		} else {
			charMap[value] = 1
		}

	}
	for index, value := range word {
		if charMap[value] == 1 {
			return index
		}
	}
	return -1
}

func main() {
	i := UniqueCharInArray("SSAAbbccd")
	if i != -1 {
		fmt.Printf("Found at index %v", i)
	} else {
		fmt.Printf("Not Found Unique Array in Given String")
	}
}
