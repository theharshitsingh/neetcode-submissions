func isAnagram(s string, t string) bool {
	if len(s)!= len(t){
		return false
	}

	count := [26]int{}

    for _, ch := range s {
        count[ch-'a']++        // increment for s
    }	

	for _ , ch := range t {
		count[ch-'a']--       // increment for t
	}

	for _, val := range count{
		if val != 0{
			return false
		}
	}
	return true

}
