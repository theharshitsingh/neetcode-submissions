func twoSum(numbers []int, target int) []int {
    
    left, right := 0, len(numbers)-1

    for left < right {
		curSum := numbers[left] + numbers[right]

		switch {
			case curSum > target:
    			right--
			case curSum < target:
    			left++
			case curSum == target:
    			return []int{left+1, right+1}
		} 
	}

    return nil

}