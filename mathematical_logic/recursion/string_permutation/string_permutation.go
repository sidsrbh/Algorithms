// 7. Permutations of a String
// Print all permutations of a given string using recursion.

package main

import "fmt"

func AllSubset(word string) []string {
	orders := []string{}
	var allSubset func(s string, idx int, current string)
	allSubset = func(s string, idx int, current string) {
		if len(s) == idx {
			temp := current
			orders = append(orders, temp)
			return
		}
		allSubset(s, idx+1, current)
		allSubset(s, idx+1, current+s[idx:idx+1])
	}
	allSubset(word, 0, "")
	return orders
}

func main() {
	fmt.Println(AllSubset("Sid"))
}
