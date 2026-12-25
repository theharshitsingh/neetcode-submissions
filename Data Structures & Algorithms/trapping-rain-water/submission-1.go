func trap(height []int) int {
    left  := 0
    right := len(height)-1

    leftMax  := 0
    rightMax := 0

    totalWater := 0

    for left < right {
        if height[left] < height[right] {
            leftMax = max(leftMax, height[left])
            totalWater += leftMax -height[left]
            left ++
        }else{
            rightMax = max(rightMax, height[right])
            totalWater += rightMax - height[right]
            right -- 
        }

    }
    return totalWater
    
}