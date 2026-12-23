func maxArea(height []int) int {
    left := 0
    right := len(height)-1

    maxWater := 0

    for left < right {
        width := right-left
        minHeight := min(height[left], height[right])

        area := width *minHeight

        if area > maxWater{
            maxWater = area
        }
        if height[left] < height[right]{
            left++
        }else{
            right--
        }
    }
    return maxWater
    
}