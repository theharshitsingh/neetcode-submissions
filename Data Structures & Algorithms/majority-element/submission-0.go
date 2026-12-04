func majorityElement(nums []int) int {
    counts := make(map[int]int)

    for _ , num:= range nums{
        counts[num]++
        if counts[num] > len(nums)/2{
            return num
        }
    } 
    return -1  
}