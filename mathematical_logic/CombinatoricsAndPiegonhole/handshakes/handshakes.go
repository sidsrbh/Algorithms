// Problem 1: Counting Handshakes
// Given n people in a room, every pair shakes hands exactly once.
// Write a function to compute the total number of handshakes.

// Hint: Each handshake is a unique pair — use combinations.

package main

func factorial(n int) int {
	if n <= 1 {
		return 1
	} else {
		return n * factorial(n-1)
	}
}

func Handshakes(n int) int {
	if n < 2 {
		return 0
	}
	return (factorial(n) / (factorial(2) * factorial(n-2)))
}

func HandhsakesEfficient(n int) int {
	if n < 2 {
		return 0
	} else {
		return n * (n - 1) / 2
	}
}
