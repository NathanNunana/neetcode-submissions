func isAnagram(s string, t string) bool {
	frequency := make(map[byte]int)
	if len(s) != len(t) {
		return false
	}
	for i := 0; i < len(s); i++ {
		frequency[s[i]]++
		frequency[t[i]]--
	}
	for _, count := range frequency {
		if count != 0 {
			return false
		}
	}
	return true
}
