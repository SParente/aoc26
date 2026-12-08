package util

import (
	"errors"
	"fmt"
	"math"
)

type Tree struct {
	root *TreeNode
}

type TreeNode struct {
	value  int
	left   *TreeNode
	right  *TreeNode
	height int
}

func NewTree() *Tree {
	return &Tree{
		root: nil,
	}
}

func newTreeNode(val int) *TreeNode {
	return &TreeNode{
		value:  val,
		height: 1,
		left:   nil,
		right:  nil,
	}
}

func (t *Tree) Insert(value int) bool {
	var err error
	t.root, err = t.insert(t.root, value)
	return err == nil
}

func (t *Tree) GetTotal() int {
	if t.root == nil {
		return 0
	}
	return t.root.GetTotal()
}

func (t *Tree) Print() {
	if t.root == nil {
		return
	}

	t.root.Print()
	fmt.Printf("\n")
}

func (n *TreeNode) Print() {
	fmt.Printf("%d ", n.value)
	if n.left == nil {
		fmt.Printf("- ")
	} else {
		n.left.Print()
	}
	if n.right == nil {
		fmt.Printf("- ")
	} else {
		n.right.Print()
	}
}

func (n *TreeNode) GetTotal() int {
	score := n.value
	if n.left != nil {
		score += n.left.GetTotal()
	}
	if n.right != nil {
		score += n.right.GetTotal()
	}
	return score
}

func height(node *TreeNode) int {
	if node != nil {
		return node.height
	}
	return 0
}

func getBalance(node *TreeNode) int {
	if node != nil {
		return height(node.left) - height(node.right)
	}
	return 0
}

func rightRotation(y *TreeNode) *TreeNode {
	x := y.left
	temp := x.right

	x.right = y
	y.left = temp

	y.height = 1 + int(math.Max(float64(height(y.left)), float64(height(y.right))))
	x.height = 1 + int(math.Max(float64(height(x.left)), float64(height(x.right))))

	return x
}

func leftRotation(x *TreeNode) *TreeNode {
	y := x.right
	temp := y.left

	y.left = x
	x.right = temp

	x.height = 1 + int(math.Max(float64(height(x.left)), float64(height(x.right))))
	y.height = 1 + int(math.Max(float64(height(y.left)), float64(height(y.right))))

	return y
}

func (t *Tree) insert(base *TreeNode, value int) (*TreeNode, error) {
	temp := newTreeNode(value)
	if base == nil {
		return temp, nil
	}

	var err error
	var v *TreeNode
	if value < base.value {
		v, err = t.insert(base.left, value)
		base.left = v
	} else if value > base.value {
		v, err = t.insert(base.right, value)
		base.right = v
	} else {
		return base, errors.New("")
	}

	base.height = 1 + int(math.Max(float64(height(base.left)), float64(height(base.right))))

	balance := getBalance(base)
	if balance > 1 && value < base.left.value {
		return rightRotation(base), nil
	}
	if balance < -1 && value > base.right.value {
		return leftRotation(base), nil
	}
	if balance > 1 && value > base.left.value {
		base.left = leftRotation(base.left)
		return rightRotation(base), nil
	}
	if balance < -1 && value < base.right.value {
		base.right = rightRotation(base.right)
		return leftRotation(base), nil
	}
	return base, err
}
