// 1. Classic Recursive Fibonacci
// Write a recursive function to compute the nth Fibonacci number.

package main

import "fmt"

func Fibonacci(n int) int {
	if n < 1 {
		return 0
	}
	if n == 1 || n == 2 {
		return 1
	}
	return Fibonacci(n-1) + Fibonacci(n-2)
}

func main() {
	fmt.Println(Fibonacci(6))
}
