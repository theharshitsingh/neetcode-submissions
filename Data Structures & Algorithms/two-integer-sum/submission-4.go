func twoSum(nums []int, target int) []int {

    seen := make(map[int]int)

    for i, val := range nums{
        if j, ok := seen[target-val]; ok{
            return []int{j,i}
        }
        seen[val]= i
    }

    return nil
}