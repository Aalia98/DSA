// https://leetcode.com/problems/subarray-sum-equals-k/?difficulty=EASY&topicSlugs=array

package main
import (
	"fmt"
)

func subarraySum(nums []int, k int) int {
    // optimized
    count, sum := 0, 0
    freq := make(map[int]int)
    freq[0] = 1

    for _, num := range nums {
        sum += num
        if j, exists := freq[sum-k]; exists {
            count += j
        }
        freq[sum]++
    }
    return count

    // brute
    // count := 0

    // for i := 0; i < len(nums); i++ {
    //     sum := 0

    //     for j := i; j < len(nums); j++ {
    //         sum += nums[j]

    //         if sum == k {
    //             count++
    //         }
    //     }
    // }

    // return count
}

func main() {
	nums := []int{1, 1, 1}
	k := 2
	fmt.Println(subarraySum(nums, k))

	nums1 := []int{1, 2, 3}
	k1 := 3
	fmt.Println(subarraySum(nums1, k1))
}