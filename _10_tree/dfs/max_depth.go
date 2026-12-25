// https://leetcode.com/problems/maximum-depth-of-binary-tree/description/

type TreeNode struct {
	Val int
	Left *TreeNode
	Right *TreeNode
}

func maxDepth(root *TreeNode) int {

	if root == nil {
		return 0
	}

	leftMax := maxDepth(root.Left)
	rightMax := maxDepth(root.Right)

	return 1 + max(leftMax, rightMax)
}

Time:  O(n)
Space: O(h)