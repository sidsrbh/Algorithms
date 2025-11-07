// Problem: Birthday Paradox Simulation

// Description:
// Given a room with
// n people, what is the minimum number of people required such that
// the probability that at least two people share the same birthday
// is greater than or equal to 50%?

// Tasks:

// Write a function to compute, for a given probability
// p
// p (say, 0.5), the minimum number of people required in a
// room such that the probability of at least one shared
// birthday is at least
// p
// p.
// Bonus: Simulate this for 365 days in a year (ignore leap years),
// and output the answer for
// p=0.5.

package main

import "fmt"

func NumberOfPeopleForSameBirthday(days int, prob float64) int {
	p := 1.0
	n := 0
	for p > (1 - prob) {
		n++
		p *= float64(days-n+1) / float64(days)
	}
	return n
}

func main() {
	fmt.Println(NumberOfPeopleForSameBirthday(365, 0.5)) // Output: 23
}
