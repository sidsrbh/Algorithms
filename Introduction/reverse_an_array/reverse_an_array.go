package main

import "fmt"

func ReverseAnArrayInPlace(arr []int) []int {
	i := len(arr)
	if i%2 == 0 {
		for start, end := 0, i-1; start < i/2 && end >= (i/2); start, end = start+1, end-1 {
			// loop body
			k := arr[start]
			arr[start] = arr[end]
			arr[end] = k
		}
	} else {
		for start, end := 0, i-1; start < (i-1)/2 && end >= ((i-1)/2)+1; start, end = start+1, end-1 {
			// loop body
			k := arr[start]
			arr[start] = arr[end]
			arr[end] = k
		}
	}
	return arr
}

func main() {
	numbers := []int{10, 20, 30, 40, 50, 200, 207}
	reverse := ReverseAnArrayInPlace(numbers)

	for index, value := range reverse {
		fmt.Printf("%v : %v \n", index, value)
	}
}
