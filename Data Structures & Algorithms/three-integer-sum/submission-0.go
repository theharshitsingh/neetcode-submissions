func threeSum(nums []int) [][]int {
    slices.Sort(nums)
    res := [][]int{}

    for i := 0; i < len(nums)-2; i++ {
        // Early exit: once the smallest element is > 0, no triplet can sum to 0
        if nums[i] > 0 {
            break
        }
        // Skip duplicate anchors
        if i > 0 && nums[i] == nums[i-1] {
            continue // same first value as before: skip
        }

        left, right := i+1, len(nums)-1
        for left < right {
            sum := nums[i] + nums[left] + nums[right]

            switch {
            case sum < 0:
                left++
            case sum > 0:
                right--
            default:
                res = append(res, []int{nums[i], nums[left], nums[right]})
                left++
                right--
                // Skip duplicate values for left and right pointers
                for left < right && nums[left] == nums[left-1] {
                    left++ // skip duplicate lefts
                }
                for left < right && nums[right] == nums[right+1] {
                    right-- // skip duplicate rights
                }
            }
        }
    }

    return res
}