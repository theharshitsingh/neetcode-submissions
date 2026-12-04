func groupAnagrams(strs []string) [][]string {
	anagramMap := make(map[[26]int][]string)

	for _, word := range strs {

        var count [26]int

        for _, char:= range word{
            count[char-'a']++
        }

	    anagramMap[count] = append(anagramMap[count],word)

	}

	var result [][]string
	for _, group := range anagramMap {
		result = append(result, group)
	}

	return result
}