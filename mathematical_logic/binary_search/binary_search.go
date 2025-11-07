package main

import "fmt"

func binarySearch(arr []int, cond func(x int) int) bool {
	end := len(arr) - 1
	start := 0
	for start <= end {
		mid := start + (end-start)/2
		val := cond(arr[mid])
		if val == 0 {
			return true
		} else if val < 0 {
			end = mid - 1
		} else {
			start = mid + 1
		}
	}
	return false
}

func main() {
	numbers := []int{10, 20, 30, 40, 50, 200}
	target := 201
	cond := func(x int) int {
		if x == target {
			return 0
		} else if x > target {
			return -1
		} else {
			return 1
		}
	}
	fmt.Printf("found: %v", binarySearch(numbers, cond))
}
