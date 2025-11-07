package main

import "fmt"

func SumOfDigits(digit int) int {
	rem := digit % 10
	digit = digit / 10
	if digit == 0 {
		return rem
	} else {
		return rem + SumOfDigits(digit)
	}
}

func main() {
	fmt.Println(SumOfDigits(2824))
}
