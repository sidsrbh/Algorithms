// 5. Count Paths in a Grid
// Given an nxm
// n×m grid, count the number of unique paths from top-left to bottom-right, moving only right or down. Use recursion.

package main

import "fmt"

func FindPaths(arr [][]int, source [2]int, target [2]int, n int, m int) [][]int {
	Orders := [][]int{}
	if target[0] > n || target[1] > m || source[0] < 0 || source[1] < 0 ||
		source[0] > n || source[1] > m || target[0] < 0 || target[1] < 0 {
		fmt.Println("Invalid Input")
		return [][]int{}
	}
	var Navigate func(row int, column int, Path []int)
	Navigate = func(row int, column int, Path []int) {
		if row >= m || column >= n {
			return
		}
		Path = append(Path, arr[row][column])
		if row == target[0] && column == target[1] {
			Orders = append(Orders, Path)
		} else {
			//right
			tmp := append([]int{}, Path...)
			Navigate(row, column+1, tmp)
			//down
			Navigate(row+1, column, tmp)
		}
	}
	Navigate(source[0], source[1], []int{})
	return Orders
}

func main() {
	arr := [][]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	source := [2]int{1, 0}
	target := [2]int{1, 2}
	paths := FindPaths(arr, source, target, 3, 2)
	for i, path := range paths {
		fmt.Printf("Path %d: %v\n", i+1, path)
	}
}
