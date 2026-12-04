func sortArray(nums []int) []int {
    
    if len(nums)<=1{
        return nums
    }

    mid := len(nums)/2

    leftHalf := sortArray(nums[:mid])
    rightHalf := sortArray(nums[mid:])

    return merge(leftHalf, rightHalf)
    
}

func merge(left []int, right []int)[]int{
    result := make([]int, 0, len(left)+len(right))

    i:= 0
    j := 0

    for i<len(left) && j <len(right){
        if left[i] <= right[j]{
            result = append(result, left[i])
            i++
        } else {
            result = append(result, right[j])
            j++
        }

    }
    result = append(result, left[i:]...)
    result = append(result, right[j:]...)

    return result
}
