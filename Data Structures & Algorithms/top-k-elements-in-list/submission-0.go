func topKFrequent(nums []int, k int) []int {
	cnt := make(map[int]int)
	for _, n := range nums {
		cnt[n]++
	}

	freqs := make([][]int, len(nums))
	for num, freq := range cnt {
		// idx = freq - 1
		freqs[freq - 1] = append(freqs[freq - 1], num)
	}

	res := []int{}
	for i := len(freqs) - 1; i >= 0; i--{
		for _, num := range freqs[i] {
			if k > 0 {
				k--
				res = append(res, num)
			}
		}
	}
	
	return res
}
