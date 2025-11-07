// 8. Recursive Binary Search
// Implement binary search recursively.

package main

import "fmt"

func RecursiveBinarySearch(arr []int, start int, end int, target int) int {
	if start > end {
		return -1
	}
	mid := start + (end-start)/2
	if arr[mid] == target {
		return mid
	}
	if arr[mid] > target {
		return RecursiveBinarySearch(arr, start, mid-1, target)
	} else {
		return RecursiveBinarySearch(arr, mid+1, end, target)
	}

}

func main() {
	arr := []int{1, 3, 5, 7, 9, 11}
	fmt.Println(RecursiveBinarySearch(arr, 0, len(arr)-1, 5)) // Output: 2
	fmt.Println(RecursiveBinarySearch(arr, 0, len(arr)-1, 9)) // Output: -1
}
