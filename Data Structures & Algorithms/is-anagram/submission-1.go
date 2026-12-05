func isAnagram(s string, t string) bool {
	if len(s)!= len(t){
		return false
	}

	countS, countT := make(map[rune]int), make(map[rune]int)

	for _ , ch := range s{
		countS[ch]++
	}

	for _, ch := range t{
		countT[ch]++
	}

	for k, v := range countS{
		if countT[k] != v{
			return false
		}
	}

	return true



}
