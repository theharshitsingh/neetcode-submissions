func characterReplacement(s string, k int) int {
    freq := make(map[byte]int)
    left := 0
    maxFreq := 0
    res := 0

    for right := 0; right < len(s); right++ {

        // Include the incoming character.
        freq[s[right]]++

        // Maintain the historical maximum frequency.
        maxFreq = max(maxFreq, freq[s[right]])

        // Shrink when the window exceeds our length bound.
        for (right-left+1)-maxFreq > k {
            freq[s[left]]--
            left++
        }

        // Record the longest achievable length.
        res = max(res, right-left+1)
    }

    return res
}