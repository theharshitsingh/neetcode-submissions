func removeElement(nums []int, val int) int {
	
    count:=0
	for _, num := range nums {
		if val!=num{
			nums[count] = num
			count++
		}
	}
	return count
}
