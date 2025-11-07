package main

import "fmt"

func Sum(n int) int {
	if n == 1 {
		return 1
	}
	if n == 0 {
		return 0
	}
	if n < 0 {
		return 0
	}
	return n + Sum(n-1)
}

func main() {
	i := -40
	fmt.Printf("Sum: %v", Sum(i))
}
