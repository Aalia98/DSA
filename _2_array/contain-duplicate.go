package main
import "fmt"

func findDuplicate(nums []int) bool {
	// brute
	freq := make(map[int]int)

	for _, num := range nums {
		freq[num]++
	}

	for _, val := range freq {
		if val > 1 {
			return true
		}
	}

	// optimized
    seen := make(map[int]bool)

    for _, num := range nums {
        if seen[num] {
            return true
        }

        seen[num] = true
    }

    return false
}

func main() {
	nums := []int{1, 2, 3, 4}

	fmt.Println(findDuplicate(nums))
}