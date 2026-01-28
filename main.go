package main

import (
	"container/heap"
	"fmt"
	"go-advanced-dsa/task"
)

// "container/heap"
// "fmt"
// sorting "go-advanced-dsa/Sorting"
// trees "go-advanced-dsa/Trees"
// "go-advanced-dsa/hashing"
// "go-advanced-dsa/heaps"

// Strings "go-advanced-dsa/Strings"

func main() {
	nums:=[]int{5, 4, 3, 2, 1}

	nums1 := CopySlice(nums) 
	nums2:=CopySlice(nums)
	nums3:=CopySlice(nums)

	fmt.Println("SelectionSort",task.SelctionSort(nums1))
	fmt.Println("BubbleSort",task.BubbleSort(nums2))
	fmt.Println("Insertion sort",task.InsertionSort(nums3))

	fmt.Println(task.ReverseString("hello"))
	fmt.Println("Palindrome ",task.IsPalindrome("madam"))

	hp:=&task.IntHeap{5,32,1,34,3}

	heap.Init(hp)

	fmt.Println("Heap Array",hp)

	heap.Push(hp,3)

	x:=heap.Pop(hp)

	fmt.Println("Popped element",x)



// // --------------------------------Sorting Functions----------------------------------------------

// 	fmt.Println("Selction sort", sorting.SelectionSort(nums1))
// 	fmt.Println("Bubble sort", sorting.BubbleSort(nums2))
// 	fmt.Println("Insertion sort",sorting.InsertionSort(nums3))

// // --------------------------------Sorting Functions----------------------------------------------

// 	fmt.Println("Reversed String is ",Strings.RevString("nirooz",6))
// 	fmt.Println("Number of vowels in string",Strings.CountVowels("nirooz"))
// 	fmt.Println("Longest substring is ",Strings.LengthOfLongestSubstring("abcabcbb"))
// 	ht:=hashing.Hashtable{}

// 	h:=ht.NewHashTable(3)
// 	fmt.Println(len(h.Buckets)) 
// 	h.Insert("first",1)
// 	h.Print("first")

// Bst:=trees.BST{}

// Bst.Insert(10)
// Bst.Insert(12)
// Bst.Insert(5)
// Bst.Insert(8)
// Bst.Insert(3)
// Bst.Insert(2)
// Bst.Insert(11)
// Bst.Insert(43)

// Bst.Search(43)
// Bst.Preorder()
// Bst.PostOrder()
// Bst.Inorder()
// Bst.Delete(5)
// Bst.Inorder()

// trees.CounterDecrease(3)

// hp:=&heaps.IntHeap{2,3,4}


// heap.Init(hp)
// heap.Push(hp,5)

// for hp.Len() > 0 {
// 		fmt.Printf("Popped elements %d \n", heap.Pop(hp))
// 	}

// 	//Custom made heap
// 	myHeap:=&heaps.MinHeap{}

// 	myHeap.Push(10)
// 	myHeap.Push(5)
// 	myHeap.Push(20)
// 	myHeap.Push(2)

// 	fmt.Println("Current Heap Array:", myHeap.Data)

// 	fmt.Println("\nExtracting Min...")
// 	min, _ := myHeap.Pop()
// 	fmt.Println("Extracted:", min) 
// 	fmt.Println("New Heap Array:", myHeap.Data)
}



func CopySlice(nums []int) []int{
	arr:=make([]int,len(nums))

	copy(arr,nums)

	return arr
}