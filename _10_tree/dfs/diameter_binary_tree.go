// https://leetcode.com/problems/diameter-of-binary-tree/

package main
type TreeNode struct {
	Val int
	Left *TreeNode
	Right *TreeNode
}

func diameterOfBinaryTree(root *TreeNode) int {
    diameter := 0

    var height func(node *TreeNode) int

    height = func(node *TreeNode) int {
        if node == nil {
            return 0
        }

        left := height(node.Left)
        right := height(node.Right)

        currentDiameter := left + right

        if currentDiameter > diameter {
            diameter = currentDiameter
        }

        return 1 + max(left, right)
    }

    height(root)

    return diameter
}

// Time:  O(n)
// Space: O(h)