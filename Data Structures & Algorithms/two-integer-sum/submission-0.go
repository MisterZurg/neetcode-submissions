func twoSum(nums []int, target int) []int {
    mp := make(map[int]int) // num->idx

	// target - num in map
	for i, num := range nums {
		v := target - num
		if prevIdx, ok := mp[v]; ok {
			return []int{prevIdx, i}
		}
		mp[num] = i
	}
	return []int{}
}
