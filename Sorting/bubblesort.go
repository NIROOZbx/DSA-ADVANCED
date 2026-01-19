package sorting


func BubbleSort(nums []int) []int {
	

	
	for i := len(nums) - 1; i >= 0; i-- {
		swapped := false
		count:=0
		for j := 0; j < i; j++ {
			if nums[j] > nums[j+1] {
				nums[j], nums[j+1] = nums[j+1], nums[j]
				swapped = true
				count+=1
				
			}
			
		}
		
		if !swapped {
			break
		}
	}
	return nums

}
