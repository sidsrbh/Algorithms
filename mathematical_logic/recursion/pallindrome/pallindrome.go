package main

import "fmt"

func CheckPalindromeRecursive(word string) bool {
	var IsPallindrome func(word string, start int, end int) bool
	IsPallindrome = func(word string, start int, end int) bool {
		if start >= end {
			return true
		}
		if word[start] != word[end] {
			return false
		}
		return IsPallindrome(word, start+1, end-1)
	}
	return IsPallindrome(word, 0, len(word)-1)
}

func main() {
	fmt.Println(CheckPalindromeRecursive("madam"))      // true
	fmt.Println(CheckPalindromeRecursive("racecar"))    // true
	fmt.Println(CheckPalindromeRecursive("palindrome")) // false
}
