package main

import "fmt"

func TowerOfHanoi(n int, from, to, aux string) int {

	if n == 1 {
		return 1
	}

	left := TowerOfHanoi(n-1, from, aux, to)
	right := TowerOfHanoi(n-1, aux, to, from)
	return left + right + 1
}

func main() {
	// Disks from largest (bottom) to smallest (top)
	ops := TowerOfHanoi(15, "A", "B", "C")
	fmt.Printf("Operations performed: %d\n", ops)
}
