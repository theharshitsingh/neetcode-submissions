func productExceptSelf(nums []int) []int {
    res := make([]int, len(nums))

    prefix := 1
    for i := 0; i < len(nums); i++ {
        res[i] = prefix   // use
        prefix *= nums[i] // then update
    }

    postfix := 1
    for i := len(nums) - 1; i >= 0; i-- {
        res[i] *= postfix   // use
        postfix *= nums[i]  // then update
    }
    return res
}