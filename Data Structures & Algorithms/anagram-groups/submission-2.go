func groupAnagrams(strs []string) [][]string {
	result := make(map[[26]int][]string) 

	for _, word := range strs{
		var count[26]int

		for _, ch := range word {
			count[ch-'a']++
		}

		result[count] = append(result[count], word)
	}

	var groups[][]string

	for _, val := range result{
		groups = append(groups, val)
	}

	return groups

}
