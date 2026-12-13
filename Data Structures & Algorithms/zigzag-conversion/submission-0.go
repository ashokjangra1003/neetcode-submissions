func convert(s string, numRows int) string {
   if numRows == 1 {
	return s
   }


   rows := make([]string,numRows)
   row := 0
   step := 1
   for _, ch :=range s {
		rows[row] += string(ch)
		if row == 0 {
			step =1
		} else if row == numRows -1{
				step = -1
		}
		row +=step
   }
   return strings.Join(rows,"")
}
