func twoSum(nums []int, target int) []int {
	seen := make(map[int]int)
    for i, v := range nums {
		need := target - v
		if j, ok := seen[need]; ok {
			if i < j {
				return []int{i, j}
			}
			return []int{j, i}
		}
		seen[v] = i
	}
	return nil
}
