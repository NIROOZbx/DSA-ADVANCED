package strings

import "fmt"

func CountVowels(s string) int {
	count := 0
	duplicates:=make(map[string]int)

	for _,val:=range s{
		switch val{           
			case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
				count++
				if _,ok:=duplicates[string(val)]; ok{
					duplicates[string(val)]++
				}else{
					duplicates[string(val)]=1
				}
		}
	}
	fmt.Println(duplicates)
	
	return count
}