func groupAnagrams(strs []string) [][]string {
	// посчитать каждую

	freq := make(map[[26]int][]string)

	for _, s := range strs {
		cnt := [26]int{}
		for _, l := range s {
			cnt[l - 'a']++
		}

		freq[cnt] = append(freq[cnt], s)
	}

	result := [][]string{}
	for _, ang := range freq {
		result = append(result, ang)
	}

	return result
}
