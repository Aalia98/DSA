// https://leetcode.com/problems/symmetric-tree/description/?difficulty=EASY&topicSlugs=array

type TreeNode struct {
	Val int
	Left *TreeNode
	Right *TreeNode
}

func compareTrees(p *TreeNode, q *TreeNode) bool {

	if p == nil && q == nil {
		return true
	}
	if p == nil || q == nil {
		return false
	}

	return p.Val == q.Val && compareTrees(p.Left, q.Left) && compareTrees(p.Right, q.Right)
}

Time:  O(n)
Space: O(h)