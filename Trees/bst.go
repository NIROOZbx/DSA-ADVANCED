package trees

import "fmt"

type Node struct {
	Val   int
	Left  *Node
	Right *Node
}
type BST struct {
	Root *Node
}

func (bst *BST) Insert(val int) {

	bst.Root = InsertRecursive(bst.Root, val)

}

// Recursively inserting node
func InsertRecursive(node *Node, val int) *Node {

	if node == nil {
		return &Node{Val: val}
	}
	if val < node.Val {
		node.Left = InsertRecursive(node.Left, val)
	} else if val > node.Val {
		node.Right = InsertRecursive(node.Right, val)
	}
	return node
}

func (bst *BST) Search(val int) {

	res := search(bst.Root, val)
	if res {
		fmt.Println("The value", val, "found")
		return
	}
	fmt.Println("Node not found")
}

//Searching if the value is in the node or not
func search(node *Node, val int) bool {

	if node == nil {
		return false

	}
	if node.Val == val {
		return true
	}

	if val < node.Val {
		return search(node.Left, val)
	}

	return search(node.Right, val)

}

//Preorder traversal
func (bst *BST) Preorder() {

	fmt.Println("*------------------Preorder---------------*")
	preorder(bst.Root)
	fmt.Println("*---------------------------------*")
}

func preorder(node *Node) {
	if node == nil {
		return
	}

	fmt.Println(node.Val)
	preorder(node.Left)
	preorder(node.Right)
}

//Post order traversal
func (bst *BST) PostOrder() {

	fmt.Println("*------------------PostOrder---------------*")
	postorder(bst.Root)
	fmt.Println("*---------------------------------*")
}

func postorder(node *Node) {
	if node == nil {
		return
	}

	postorder(node.Left)
	postorder(node.Right)
	fmt.Println(node.Val)
}

//Inorder traversal
func (bst *BST) Inorder() {

	fmt.Println("*------------------Inorder---------------*")
	inorder(bst.Root)
	fmt.Println("*---------------------------------*")
}

func inorder(node *Node) {
	if node == nil {
		return
	}

	inorder(node.Left)
	fmt.Println(node.Val)
	inorder(node.Right)
}

func (bst *BST) Delete(val int) {
	bst.Root = delete(bst.Root, val)
}

func delete(node *Node, val int) *Node {
	if node == nil {
		return nil
	}

	if val < node.Val {
		node.Left = delete(node.Left, val)
	} else if val > node.Val {
		node.Right = delete(node.Right, val)
	} else {
		if node.Left == nil && node.Right == nil {
			return nil
		}

		if node.Left == nil {
			return node.Right
		}

		if node.Right == nil {
			return node.Left
		}


		successor := maxNodeValue(node.Left)
		fmt.Println("Predecesoor",successor.Val)
		node.Val = successor.Val
		node.Left = delete(node.Left, successor.Val)

	}

	return node

}


//Sucessor node deletion 
	func miniValueNode(node *Node) *Node {
		current := node

		fmt.Println(current.Val)

		for current.Right != nil {
			current = current.Right
		}

		fmt.Println(current.Val)

		return current
	}

//Predecesoor node deletion
func maxNodeValue(node *Node)*Node{

	current:=node

	for current.Right!=nil{
		current=current.Right
	}


	return current

}

func CounterDecrease(count int){

	if count==0{
		return
	}
	count-=1
	fmt.Println(count)
	CounterDecrease(count)
	
}