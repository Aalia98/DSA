// https://leetcode.com/problems/path-sum-ii/description/?difficulty=EASY&topicSlugs=array

// https://leetcode.com/problems/path-sum/description/?difficulty=EASY&topicSlugs=array

type TreeNode struct {
	Val int
	Left *TreeNode
	Right *TreeNode
}

func pathSum(root *TreeNode, targetSum int) [][]int {
    result := [][]int{}
    path := []int{}

    var dfs func(node *TreeNode, remainingSum int)

    dfs = func(node *TreeNode, remainingSum int) {
        if node == nil {
            return
        }

        path = append(path, node.Val)
        remainingSum -= node.Val

        if node.Left == nil && node.Right == nil {
            if remainingSum == 0 {
                temp := make([]int, len(path))
                copy(temp, path)

                result = append(result, temp)
            }
        }
        dfs(node.Left, remainingSum)
        dfs(node.Right, remainingSum)

        path = path[:len(path)-1]
    }

    dfs(root, targetSum)

    return result
}

// Time:  O(nxh)
// Space: O(h)