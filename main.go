package main

import (
	"fmt"
	sorting "go-advanced-dsa/Sorting"
	"go-advanced-dsa/hashing"

	Strings "go-advanced-dsa/Strings"
)

func main() {
	nums:=[]int{5, 4, 3, 2, 1}

	nums1 := CopySlice(nums) 
	nums2:=CopySlice(nums)
	nums3:=CopySlice(nums)

// --------------------------------Sorting Functions----------------------------------------------

	fmt.Println("Selction sort", sorting.SelectionSort(nums1))
	fmt.Println("Bubble sort", sorting.BubbleSort(nums2))
	fmt.Println("Insertion sort",sorting.InsertionSort(nums3))

// --------------------------------Sorting Functions----------------------------------------------

	fmt.Println("Reversed String is ",Strings.RevString("nirooz",6))
	fmt.Println("Number of vowels in string",Strings.CountVowels("nirooz"))
	fmt.Println("Longest substring is ",Strings.LengthOfLongestSubstring("abcabcbb"))
	ht:=hashing.Hashtable{}

	h:=ht.NewHashTable(3)
	fmt.Println(len(h.Buckets)) 
	h.Insert("first",1)
	h.Print("first")

}

func CopySlice(nums []int) []int{
	arr:=make([]int,len(nums))

	copy(arr,nums)

	return arr
}