
func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	first := strs[0]

	for i, ch := range first {

		for j := 1; j < len(strs); j++ {
			if i >= len(strs[j]) || rune(strs[j][i]) != ch {
				return first[:i]
			}
		}
	}

	return first
}