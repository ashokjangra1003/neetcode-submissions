func isAnagram(s string, t string) bool {
if len(s) != len(t){//compare the length first or string 
	return false
}

string1map := make(map[rune]int)  //make empty map1
string2map := make(map[rune]int) //make empy map2

for _ , ch := range s { //count s
	string1map[ch]++
}
for _ , ch := range t { //count t
	string2map[ch]++
}


for ch ,c := range string1map { //campare both ch 
	if string2map[ch] != c {
		return false 
	}

}
return true 

}
