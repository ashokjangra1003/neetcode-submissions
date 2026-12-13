func topKFrequent(nums []int, k int) []int {
    count := make(map[int]int)

	for _, num := range nums {
		count[num]++
	}
	keys := []int{}
	for  num  := range count {
		keys = append(keys, num)
	} 
	sort.Slice(keys , func(a,b int)bool{
		return count[keys[a]] > count[keys[b]]
	})
	return keys[:k]
}