package task

import ()

func ReverseString(s string) string {

	var newStr string

	for i := len(s) - 1; i >= 0; i-- {

		newStr += string(s[i])

	}
	return newStr

}

func IsPalindrome(s string) bool {
	if s == ReverseString(s) {
		return true
	}

	return false
}
