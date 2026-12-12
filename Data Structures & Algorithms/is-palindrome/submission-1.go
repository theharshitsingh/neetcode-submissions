func isPalindrome(s string) bool {

    r := []rune(s)
    left, right  := 0, len(r)-1

    for left < right {
        // skip non-alphanumeric from the left
        for left < right && !isAlphaNum(r[left]){
            left++

        }
        // skip non-alphanumeric from the right
        for left < right && !isAlphaNum(r[right]){
            right--

        }
        // compare (case-insensitive)
        if unicode.ToLower(r[left]) != unicode.ToLower(r[right]){
            return false
        }
        left++
        right--
    }
    return true
}

func isAlphaNum(c rune)bool {
    return unicode.IsLetter(c) || unicode.IsDigit(c)
}