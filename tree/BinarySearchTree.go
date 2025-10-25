package main

type TreeNode struct {
	val         interface{}
	left, right *TreeNode
}

// 中序遍历迭代器 左 根 右
type BstInfixIterator struct {
	stack []*TreeNode
}

func constructorBstInfixIterator(root *TreeNode) BstInfixIterator {
	bst := BstInfixIterator{
		stack: []*TreeNode{},
	}
	cur := root
	for cur != nil {
		bst.stack = append(bst.stack, cur)
		cur = cur.left
	}
	return bst
}

func (bst *BstInfixIterator) Next() interface{} {
	node := bst.stack[len(bst.stack)-1]
	bst.stack = bst.stack[:len(bst.stack)-1]
	cur := node.right
	if cur != nil {
		for cur != nil {
			bst.stack = append(bst.stack, cur)
			cur = cur.left
		}
	}
	return node.val
}

func (bst *BstInfixIterator) HasNext() bool {
	return len(bst.stack) > 0
}

//前序遍历迭代器 根 左 右

type BstPreorderIterator struct {
	stack []*TreeNode
}

func constructorBstPreoderIterator(root *TreeNode) BstPreorderIterator {
	bst := BstPreorderIterator{
		stack: []*TreeNode{},
	}
	if root != nil {
		bst.stack = append(bst.stack, root)
	}
	return bst
}

func (bst *BstPreorderIterator) Next() interface{} {
	node := bst.stack[len(bst.stack)-1]
	bst.stack = bst.stack[:len(bst.stack)-1]
	if node.right != nil {
		bst.stack = append(bst.stack, node.right)
	}
	if node.left != nil {
		bst.stack = append(bst.stack, node.left)
	}
	return node.val
}

func (bst *BstPreorderIterator) HasNext() bool {
	return len(bst.stack) > 0
}

//后序遍历 左 右 根

type BstPostorderIterator struct {
	stack []*TreeNode
	pre   *TreeNode
}

func constructorBstPostorderIterator(root *TreeNode) BstPostorderIterator {
	bst := BstPostorderIterator{
		stack: []*TreeNode{},
	}
	cur := root
	for cur != nil {
		bst.stack = append(bst.stack, cur.left)
		cur = cur.left
	}
	return bst
}

func (bst *BstPostorderIterator) Next() interface{} {
	node := bst.stack[len(bst.stack)-1]
	if node.right != nil || node.right == bst.pre {
		bst.stack = bst.stack[:len(bst.stack)-1]
		bst.pre = node
		return node.val
	} else {
		cur := node.right
		for cur != nil {
			bst.stack = append(bst.stack, cur)
			cur = cur.left
		}
		return bst.Next()
	}
}

func (bst *BstPostorderIterator) HasNext() bool {
	return len(bst.stack) > 0
}
