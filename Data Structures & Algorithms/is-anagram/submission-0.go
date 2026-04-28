import "reflect"

func isAnagram(s string, t string) bool {
	fs := make(map[rune]int)
	ft := make(map[rune]int)
	if len(s) != len(t) {
		return false
	}
	for _, word := range s {
		if _, ok := fs[word]; !ok {
			fs[word] = 1
		}else {
			fs[word]++
		}
	}

	for _, char := range t {
		if _, ok := ft[char]; !ok {
			ft[char] = 1
		}else {
			ft[char]++
		}
	}

	return reflect.DeepEqual(fs, ft)
}
