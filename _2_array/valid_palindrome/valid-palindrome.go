// https://leetcode.com/problems/valid-palindrome/description/?difficulty=EASY&page=1&topicSlugs=array

package main
import (
	"fmt"
	"unicode"
)

func isPalindrome(s string) bool {
    if len(s) == 0 {
        return true
    }
    str := []rune{}

    for _, ch := range s {
        if unicode.IsDigit(ch) || unicode.IsLetter(ch) {
            str = append(str, unicode.ToLower(ch))
        }
    }

    m, n := 0, len(str)-1
    for m < n {
        if str[m] != str[n] {
            return false
        }
        m++
        n--
    }
    return true
}

func main() {
	s1 := "A man, a plan, a canal: Panama"
	fmt.Println(isPalindrome(s1))

	s2 := "race a car"
	fmt.Println(isPalindrome(s2))

	s3 := " "
	fmt.Println(isPalindrome(s3))
}