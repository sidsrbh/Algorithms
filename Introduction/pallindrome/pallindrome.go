package main

import "fmt"

func CheckPallindrome(word string) bool {
	i := len(word)
	if i%2 == 0 {
		for start, end := 0, i-1; start < i/2 && end >= (i/2); start, end = start+1, end-1 {
			// loop body
			if word[start] != word[end] {
				return false
			}
		}
		return true
	} else {
		for start, end := 0, i-1; start < (i-1)/2 && end >= ((i-1)/2)+1; start, end = start+1, end-1 {
			// loop body
			if word[start] != word[end] {
				return false
			}
		}
		return true

	}
}

func main() {
	isPallindrome := CheckPallindrome("ABChDBA")

	fmt.Printf("Is Pallindrome: %v", isPallindrome)
}
