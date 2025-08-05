package main

type BST struct {
	val   int
	left  *BST
	right *BST
}

// 中序遍历将搜索二叉树转换成有序的双向链表
func treeToDoublyList(root *BST) *BST {
	var head *BST
	var pre *BST = nil
	var dfs func(cur *BST)
	dfs = func(cur *BST) {
		if cur == nil {
			return
		}
		dfs(cur.left)
		if pre != nil {
			pre.right, cur.left = cur, pre
		} else { //记录头节点
			head = cur
		}
		pre = cur
		dfs(cur.right)
	}
	dfs(root)
	head.left, pre.right = pre, head
	return head
}
