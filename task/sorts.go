package task

func SelctionSort(nums []int) []int {

	for i := 0; i < len(nums); i++ {
		min := i
		for j := i + 1; j < len(nums); j++ {

			if nums[min] > nums[j] {

				min = j

			}

		}
		nums[i], nums[min] = nums[min], nums[i]

	}

	return nums

}

func BubbleSort(nums []int) []int {

	for i := len(nums) - 1; i >= 0; i-- {
		for j := 0; j < len(nums)-1; j++ {
			if nums[j] > nums[j+1] {
				nums[j], nums[j+1] = nums[j+1], nums[j]
			}
		}
	}

	return nums

}

func InsertionSort(nums []int) []int {

	for i := 1; i < len(nums); i++ {
		key := nums[i]
		j := i - 1

		for j >= 0 && nums[j] > key {
			nums[j+1] = nums[j]
			j--

		}
		nums[j+1] = key
	}

	return nums
}
