func characterReplacement(s string, k int) int {

    freq := make(map[byte]int)
    left := 0
    maxFreq := 0
	res := 0

    for right :=0; right <len(s); right ++{
        freq[s[right]]++
        maxFreq = max(maxFreq, freq[s[right]])

        for (right-left+1) - maxFreq >k {
            freq[s[left]]--
            left++
        }
		res = max(res,right-left+1)
    }
    return res
    
}