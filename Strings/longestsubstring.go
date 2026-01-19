package strings



// abcabcbb
//Brute force 
// func LengthOfLongestSubstring(s string) int {

// 	maxlen:=0


// 	for i := 0; i < len(s); i++ {
// 		set := make(map[byte]int)
// 		for j := i; j < len(s); j++ {
// 			fmt.Println("Map before",set)

			
// 			if set[s[j]]==1{
// 				break
// 			}
// 			len:=j-i+1

// 			maxlen=max(len,maxlen)


// 			set[s[j]]=1
// 			fmt.Println("Map after",set)
// 		}
// 	}

// 	return maxlen
// }

func LengthOfLongestSubstring(s string) int {

	maxlen:=0

	set:=make(map[byte]int)

	for i:=0;i<len(s);i++{
		set[s[i]]=-1
	}


	l:=0
	r:=0


	for r<len(s){
		if _,ok:=set[s[r]]; ok{
			l=set[s[r]]+1
			set[s[r]]=r
		}
		
		if set[s[r]]>=l{ 
		len:=r-l+1
		maxlen=max(len,maxlen)
		}
		r++
	}

	return maxlen


}