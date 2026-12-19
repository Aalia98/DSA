package main

import "fmt"

func lengthOfLongestSubstring(s string) int {
	// optimized
	mp := make(map[byte]bool)
	maxi := 0
	left := 0

	for right := 0; right < len(s); right++ {
		for mp[s[right]] {
			delete(mp, s[left])
			left++
		}
		mp[s[right]] = true

		if right-left+1 > maxi {
			maxi = right-left+1
		}
	}
	return maxi

	// brute
    // maxLength := 0

    // for i := 0; i < len(s); i++ {
    //     seen := make(map[byte]bool)

    //     for j := i; j < len(s); j++ {
    //         if seen[s[j]] {
    //             break
    //         }

    //         seen[s[j]] = true

    //         currentLength := j - i + 1

    //         if currentLength > maxLength {
    //             maxLength = currentLength
    //         }
    //     }
    // }

    // return maxLength
}

func main() {
	s := "abcabcbb"
	fmt.Println(lengthOfLongestSubstring(s))
}

// TC - O(n)
// SC - O(n)