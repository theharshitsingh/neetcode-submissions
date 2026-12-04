func topKFrequent(nums []int, k int) []int {
	// Step 1: Count the frequencies of each number (The Tally)
	counts := make(map[int]int)
	for _, num := range nums {
		counts[num]++
	}

	// Step 2: Create the Leaderboard Wall (Buckets)
	// Why len(nums) + 1? Because if the array is [7, 7, 7], 
	// the number 7 appears 3 times. We need a bucket at index 3!
	buckets := make([][]int, len(nums)+1)

	// Step 3: Put numbers into their matching frequency bucket
	for num, freq := range counts {
		buckets[freq] = append(buckets[freq], num)
	}

	// Step 4: Walk backward down the wall (from highest frequency to lowest)
	var result []int
	for i := len(buckets) - 1; i >= 0; i-- {
		// If there are numbers in this bucket, add them to our result
		for _, num := range buckets[i] {
			result = append(result, num)
			
			// As soon as we have K items, we are done!
			if len(result) == k {
				return result
			}
		}
	}

	return result
}