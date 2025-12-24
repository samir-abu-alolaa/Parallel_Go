package main

import (
	"fmt"
)

type BSTNode struct {
	key         int
	left, right *BSTNode
}

type BST struct {
	nodeCounter int
	root        *BSTNode
}

// Add element to BST
func (bst *BST) addElement(element int) {
	if bst.root == nil {
		bst.root = &BSTNode{key: element}
		bst.nodeCounter++
	} else {
		bst.root.insert(element)
		bst.nodeCounter++
	}
}

func (node *BSTNode) insert(element int) {
	if node.key > element {
		if node.left == nil {
			node.left = &BSTNode{key: element}
		} else {
			node.left.insert(element)
		}
	} else {
		if node.right == nil {
			node.right = &BSTNode{key: element}
		} else {
			node.right.insert(element)
		}
	}
}

// Delete element from BST
func (bst *BST) deleteElement(element int) {
	if bst.root == nil {
		fmt.Println("You are trying to delete in an empty tree")
		return
	}

	bst.root = bst.root.delete(element)
	bst.nodeCounter-- // Update node count
}

// Recursive delete function
func (node *BSTNode) delete(element int) *BSTNode {
	if node == nil {
		return nil
	}

	// Search for the node to delete
	if element < node.key {
		node.left = node.left.delete(element)
	} else if element > node.key {
		node.right = node.right.delete(element)
	} else {
		// Case 1: No children (leaf node)
		if node.left == nil && node.right == nil {
			return nil
		}

		// Case 2: One child (either left or right)
		if node.left == nil {
			return node.right
		}
		if node.right == nil {
			return node.left
		}

		// Case 3: Two children (find in-order successor)
		successor := findMin(node.right)
		node.key = successor.key
		node.right = node.right.delete(successor.key) // Delete the successor
	}

	return node
}

// Helper function to find the smallest node in a subtree
func findMin(node *BSTNode) *BSTNode {
	for node.left != nil {
		node = node.left
	}
	return node
}

// In-order traversal
func (node *BSTNode) inorder() {
	if node != nil {
		node.left.inorder()
		fmt.Print(node.key, " ")
		node.right.inorder()
	}
}

// Main function to test
func main() {
	var bst BST
	bst.addElement(5)
	bst.addElement(3)
	bst.addElement(7)
	bst.addElement(2)
	bst.addElement(4)
	bst.addElement(6)
	bst.addElement(8)

	fmt.Println("BST before deletion:")
	bst.root.inorder()
	fmt.Println()

	bst.deleteElement(3)

	fmt.Println("BST after deletion of 3:")
	bst.root.inorder()
	fmt.Println()
}
