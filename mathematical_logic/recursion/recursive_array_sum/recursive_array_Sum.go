package main

import "fmt"

func RecursiveSumOfArray(arr []int) int {
	if len(arr) == 0 {
		return 0
	}
	if len(arr) == 1 {
		return arr[0]
	} else {
		curr := arr[0]
		arr = arr[1:]
		return curr + RecursiveSumOfArray(arr)
	}
}

func main() {
	fmt.Println(RecursiveSumOfArray([]int{1, 2, 3, 4, 14, 17, 250})) // 10
	fmt.Println(RecursiveSumOfArray([]int{}))                        // 0
}
