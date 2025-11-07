// 94. Binary Tree Inorder Traversal
// Easy
// Topics
// premium lock icon
// Companies
// Given the root of a binary tree, return the inorder traversal of its nodes' values.

// Example 1:

// Input: root = [1,null,2,3]

// Output: [1,3,2]

// Explanation:

// Example 2:

// Input: root = [1,2,3,4,5,null,8,null,null,6,7,9]

// Output: [4,2,6,5,7,1,3,9,8]

// Explanation:

// Example 3:

// Input: root = []

// Output: []

// Example 4:

// Input: root = [1]

// Output: [1]

// Constraints:

// The number of nodes in the tree is in the range [0, 100].
// -100 <= Node.val <= 100

// Follow up: Recursive solution is trivial, could you do it iteratively?

package main

import "fmt"

// Definition for a binary tree node.
// For any node at index i:
// Left child: 2*i + 1
// Right child: 2*i + 2
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func Loadtree(arr []int) *TreeNode {
	myarr := append([]int{}, arr...)
	for i := 0; i < len(arr); i++ {
		if arr[i] == -1 {
			newArr := make([]int, len(myarr)+2)
			for j := 0; j <= 2*i; j++ {
				newArr[j] = myarr[j]
			}
			newArr[2*i+1] = -1
			newArr[2*i+2] = -1
			for k := 2*i + 3; k < len(newArr); k++ {
				newArr[k] = myarr[k-2]
			}
			myarr = append([]int{}, newArr...)
		}
	}
	fmt.Println(myarr)
	var build func(idx int) *TreeNode

	build = func(idx int) *TreeNode {
		if idx >= len(myarr) || myarr[idx] == -1 {
			return nil
		}
		node := TreeNode{Val: myarr[idx]}
		node.Left = build(2*idx + 1)
		node.Right = build(2*idx + 2)
		return &node
	}
	return build(0)
}

func InOrderTraversal(root *TreeNode) []int {

	var dfs func(root *TreeNode)
	path := []int{}
	dfs = func(root *TreeNode) {
		if root == nil {
			return
		}
		dfs(root.Left)
		path = append(path, root.Val)
		dfs(root.Right)
	}
	dfs(root)
	fmt.Println(path)
	return path
}

func main() {
	arr := []int{1, -1, 2, 3} // represents [1, null, 2, 3]
	root := Loadtree(arr)
	fmt.Println(InOrderTraversal(root)) // Output: [1 3 2]
}
