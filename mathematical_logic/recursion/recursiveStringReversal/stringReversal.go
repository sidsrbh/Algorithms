package main

import "fmt"

func Reverse(word string) string {
	if len(word) <= 1 {
		return word
	}
	char := (string)(word[len(word)-1])
	word = word[:len(word)-1]
	return char + Reverse(word)
}

func main() {
	fmt.Println(Reverse("world"))
}
