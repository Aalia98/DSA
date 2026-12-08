// https://leetcode.com/problems/balanced-binary-tree/submissions/2212531572/?difficulty=EASY&topicSlugs=array

package main

type TreeNode struct {
	Val int
	Left *TreeNode
	Right *TreeNode
}

func isBalanced(root *TreeNode) bool {
    var height func(node *TreeNode) int

    height = func(node *TreeNode) int {
        if node == nil {
            return 0
        }

        left := height(node.Left)
        right := height(node.Right)

        if left == -1 {
            return -1
        }
        if right == -1 {
            return -1
        }
        diff := left - right

        if diff > 1 || diff < -1 {
            return -1
        }

        return 1 + max(left, right)
    }

    return height(root) != -1
}

// Time:  O(n)
// Space: O(h)