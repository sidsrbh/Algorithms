//How many unique ways to arrange k objects out of n?

package main

func factorial(n int) int {
	if n <= 1 {
		return 1
	} else {
		return n * factorial(n-1)
	}
}

func WaysOfArrangement(n int, k int) int {
	if n < k {
		return 0
	}
	return factorial(n) / factorial(n-k)
}

func WaysOfArrangementEfficient(n int, k int) int {
	if n < k || k < 0 {
		return 0
	}
	result := 1
	for i := n; i >= n-k+1; i-- {
		result *= i
	}
	return result
}
