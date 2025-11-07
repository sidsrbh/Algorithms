// Given an m x n grid of characters board and a string word, return true if word exists in the grid.

// The word can be constructed from letters of sequentially adjacent cells, where adjacent cells are horizontally or vertically neighboring. The same letter cell may not be used more than once.

// Example 1:

// Input: board = [["A","B","C","E"],["S","F","C","S"],["A","D","E","E"]], word = "ABCCED"
// Output: true
// Example 2:

// Input: board = [["A","B","C","E"],["S","F","C","S"],["A","D","E","E"]], word = "SEE"
// Output: true
// Example 3:

// Input: board = [["A","B","C","E"],["S","F","C","S"],["A","D","E","E"]], word = "ABCB"
// Output: false

// Constraints:

// m == board.length
// n = board[i].length
// 1 <= m, n <= 6
// 1 <= word.length <= 15
// board and word consists of only lowercase and uppercase English letters.

// Follow up: Could you use search pruning to make your solution faster with a larger board?
package main

func exist(board [][]byte, word string) bool {
	visited := make([][]bool, len(board))
	rows, col := len(board), len(board[0])
	for i := range board {
		visited[i] = make([]bool, len(board[0]))
	}
	var dfs func(x, y, idx int) bool
	dfs = func(x, y, idx int) bool {
		if x < 0 || x >= rows || y < 0 || y >= col || visited[x][y] || word[idx] != board[x][y] {
			return false
		}
		if idx >= len(word)-1 {
			return true
		}
		visited[x][y] = true
		defer func() { visited[x][y] = false }()
		res := dfs(x, y+1, idx+1) || dfs(x+1, y, idx+1) || dfs(x-1, y, idx+1) || dfs(x, y-1, idx+1)
		return res
	}
	for i, k := range board {
		for j, _ := range k {

			if dfs(i, j, 0) {
				return true
			}
		}
	}
	return false
}

// func main() {
// 	board := [][]byte{
// 		{'A', 'B', 'C', 'E'},
// 		{'S', 'F', 'C', 'S'},
// 		{'A', 'D', 'E', 'E'},
// 	}

// 	tests := []struct {
// 		word   string
// 		expect bool
// 	}{
// 		{"ABCCED", true},
// 		{"SEE", true},
// 		{"ABCB", false},
// 	}

// 	for _, test := range tests {
// 		fmt.Printf("Testing word: %s\n", test.word)
// 		result := exist(board, test.word)
// 		fmt.Printf("Result: %v (Expected: %v)\n\n", result, test.expect)
// 	}
// }
