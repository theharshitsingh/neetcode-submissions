func twoSum(numbers []int, target int) []int {
    
    seen := make(map[int]int)

    for i, val := range numbers {
        if j, ok := seen[target-val]; ok {
            return []int{j+1,i+1}

        }
        seen[val] = i 
    }
    return nil
    
}