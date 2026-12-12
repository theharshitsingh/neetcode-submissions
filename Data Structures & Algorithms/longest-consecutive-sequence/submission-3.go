func longestConsecutive(nums []int) int {
    numSet := make(map[int]bool)
    for _, num := range nums {
        numSet[num] = true
    }

    longestStreak := 0
    for num := range numSet {          // ← distinct values, no duplicates
        if !numSet[num-1] {            // start of a run
            currentNum := num
            currentStreak := 1

            for numSet[currentNum+1] { // walk while next exists
                currentNum++
                currentStreak++
            }

            if currentStreak > longestStreak {
                longestStreak = currentStreak
            }
        }
    }
    return longestStreak
}