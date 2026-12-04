func longestCommonPrefix(strs []string) string {
    if len(strs) == 0{
        return ""
    }

    first := strs[0]

    for i:=0 ; i<len(first); i++{

        currentChar := first[i]

        for j:=1 ; j<len(strs); j++{

            if i>= len(strs[j]) || strs[j][i] != currentChar{
                return first[:i]
            }
        }
    }
    return first
    
}
