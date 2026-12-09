// https://leetcode.com/problems/balanced-binary-tree/submissions/2212531572/?difficulty=EASY&topicSlugs=array

package main

type TreeNode struct {
	Val int
	Left *TreeNode
	Right *TreeNode
}

func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	if root == nil {
        return nil
    }

    if p == root || q == root {
        return root
    }

    if p.Val < root.Val && q.Val < root.Val {
        return lowestCommonAncestor(root.Left, p, q)
    } else if p.Val > root.Val && q.Val > root.Val {
        return lowestCommonAncestor(root.Right, p, q)
    }

    return root
}

// Complexity
// - Time: O(h)
// - Space: O(h)
// - Balanced BST: O(log n)
// - Skewed BST: O(n)