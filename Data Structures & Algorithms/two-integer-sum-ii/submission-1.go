func twoSum(numbers []int, target int) []int {
    
    left, right := 0, len(numbers)-1

    for left < right {
		sum := numbers[left] + numbers[right]

		switch {
			case sum > target:
    			right--
			case sum < target:
    			left++
			case sum == target:
    			return []int{left+1, right+1}
		} 
	}

    return nil

}