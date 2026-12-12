func twoSum(nums []int, target int) []int {

	makemap := make(map[int]int)

	for i , num := range nums {

		needed := target - num //7- 3 = 4

		if j , ok := makemap[needed] ; ok { //check ,makemap have neeede value if ok then return the pre index which is j and if not then go and insert the num value into map its' go on 
			return []int{j,i}
		}
		 
		 makemap[num] = i  //insert into the map 
	}
return nil  //for end of func 
    //Time :  O(n)
	//Space : O(1)
}
