func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	// Наполняем
	sm := make(map[string]int)
	for _, lt := range s {
		sm[string(lt)]++
	}

	tm := make(map[string]int)
	for _, lt := range t {
		tm[string(lt)]++
	}

	for lt, cnt := range sm {
		got := tm[lt]
		if cnt != got {
			return false
		}
	}
	
	for lt, cnt := range tm {
		got := sm[lt]
		if cnt != got {
			return false
		}
	}

	return true
}
