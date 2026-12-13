func rotate(matrix [][]int) {
   n := len(matrix)

   for i:= 0 ; i < n ; i++{
for j:= i+1 ; j < n ; j ++{
	matrix[i][j],matrix[j][i] = matrix[j][i] ,matrix[i][j]
}


   }
for i := 0 ; i < n; i++{

L , R := 0 , n -1 
for L < R {
	matrix[i][L],matrix[i][R] = matrix[i][R] ,matrix[i][L]
	L++
R--
}


}







}