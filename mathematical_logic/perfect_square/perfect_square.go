package main

import "fmt"

// BinarySearchInRange performs a binary search between 'start' and 'end'
// using a condition function that returns:
//
//	 0 if the mid value is a match,
//	<0 if the actual target is higher (go right),
//	>0 if the actual target is lower (go left).
func BinarySearchInRange(start int, end int, condition func(int) int) int {
	// Continue searching while the range is valid
	for start <= end {
		// Calculate the middle index to avoid integer overflow
		mid := start + (end-start)/2

		// Evaluate the condition function at mid
		comp := condition(mid)

		// If condition returns 0, we've found the target
		if comp == 0 {
			return mid
		} else if comp < 0 {
			// If condition < 0, it means mid is too small,
			// so we move the search space to the right half
			start = mid + 1
		} else {
			// If condition > 0, it means mid is too large,
			// so we move the search space to the left half
			end = mid - 1
		}
	}

	// If the loop completes without finding a match,
	// return -1 indicating not found
	return -1
}

func main() {
	i := 25

	// Check for negative input (cannot have square root)
	if i < 0 {
		fmt.Printf("Not A Perfect Square")
	}

	// Perform binary search to find integer square root of i
	sqrt := BinarySearchInRange(0, i/2, func(x int) int {
		// If x*x equals the number, we found the square root
		if x*x == i {
			return 0
			// If x*x is less than i, we need to search higher values
		} else if x*x < i {
			return -1
			// If x*x is greater than i, we need to search lower values
		} else {
			return 1
		}
	})

	// Check if a valid square root was found
	if sqrt > 0 {
		fmt.Printf("Perfect Square, root is : %v", sqrt)
	} else {
		fmt.Printf("Not A Perfect Square")
	}
}
