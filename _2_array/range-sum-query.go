// https://leetcode.com/problems/range-sum-query-immutable/description/?difficulty=EASY&page=1&topicSlugs=array

package main

func rangeSum(nums []int, left, right int) int {
	// optimized
	prefix := make([]int, len(nums))

    prefix[0] = nums[0]

    for i := 1; i < len(nums); i++ {
        prefix[i] = prefix[i-1] + nums[i]
    }

    if left == 0 {
        return prefix[right]
    }

    return prefix[right] - prefix[left-1]

	// brute force
	// sum := 0
	
	// for i := left; i <= len(nums)-right+1; i++ {
	// 	sum += nums[i]
	// }

	// return sum
}