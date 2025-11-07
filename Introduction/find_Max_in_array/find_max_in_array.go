package main

import (
	"fmt"
	"math"
)

func GetMaxElement(arr []int) int {
	max := math.MinInt
	for _, value := range arr {
		if value > max {
			max = value
		}
	}
	return max
}

func main() {
	numbers := []int{10, 20, 30, 40, 50, 200}
	max := GetMaxElement(numbers)
	fmt.Printf("Max: %v \n", max)
}
