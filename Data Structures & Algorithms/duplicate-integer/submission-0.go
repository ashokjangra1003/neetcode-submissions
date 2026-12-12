func hasDuplicate(nums []int) bool {

	emptymap := make(map[int]int)

	for i , num := range nums {

		if _ , ok := emptymap[num];  ok {
			return  true 
		}
		emptymap[num] = i 

	}

    return false
}
