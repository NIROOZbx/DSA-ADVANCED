package strings



func RevString(s string, i int) string {

	if i == 0 {
		return ""
	}

	return string(s[i-1])+RevString(s,i-1)
}