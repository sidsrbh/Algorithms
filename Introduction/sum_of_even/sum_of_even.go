package main

import "fmt"

func SumOfEven(arr []int) int {
	sum := 0
	for _, value := range arr {
		if value%2 == 0 {
			sum = sum + value
		}
	}
	return sum
}

func main() {
	numbers := []int{10, 20, 30, 40, 50, 200, 150, 144, 334}
	sum := SumOfEven(numbers)
	fmt.Printf("Sum: %v \n", sum)
}
