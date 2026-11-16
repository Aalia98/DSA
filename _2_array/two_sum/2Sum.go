// https://leetcode.com/problems/two-sum/description/

package main

import "fmt"

func twoSum(nums []int, target int) []int {

	// brute force approach
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}

	// optimized approach
    mp := make(map[int]int)

    for i, num := range nums {
        if j, ok := mp[target-num]; ok {
            return []int{j, i}
        }

        mp[num] = i
    }

    return nil
}

func main() {
	nums1 := []int{2,7,11,15}
	target1 := 9

	fmt.Println(twoSum(nums1, target1))

	nums2 := []int{3,2,4}
	target2 := 6

	fmt.Println(twoSum(nums2, target2))

	nums3 := []int{3,3}
	target3 := 6

	fmt.Println(twoSum(nums3, target3))
}