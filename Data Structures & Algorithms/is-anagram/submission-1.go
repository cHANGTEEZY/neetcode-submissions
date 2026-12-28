func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	count := make(map[rune]int, len(s))

	for _,s1 := range s {
		count[s1]++
	}

	for _,t1 := range t {
		count[t1]--
		if count[t1] < 0 {
			return false
		}
	}

	return true
}
