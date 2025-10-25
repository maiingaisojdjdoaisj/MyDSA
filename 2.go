package main

import (
	"fmt"
	"strconv"
)

type Node struct {
	son [26]*Node
	end bool
}

type Trie struct {
	root *Node
}

func Constructor() Trie {
	return Trie{&Node{}}
}

func (t Trie) Insert(word string) {
	//内存地址类型 cur为中间替代值
	cur := t.root
	for _, c := range word {
		c -= 'a'
		if cur.son[c] == nil {
			cur.son[c] = &Node{}
		}
		//cur为中间替代值 cur指向root.son[c] (root指的是上一个节点)
		cur = cur.son[c]
	}
	cur.end = true
}

func (t Trie) find(word string) int {
	cur := t.root
	for _, c := range word {
		c -= 'a'
		if cur.son[c] == nil {
			return 0
		}
		cur = cur.son[c]
	}
	if cur.end {
		return 2
	}
	return 1
}

func (t Trie) Search(word string) bool {
	return t.find(word) == 2
}

func (t Trie) StartsWith(prefix string) bool {
	return t.find(prefix) != 0
}

// 辅助函数：创建二叉树
func createTree() *TreeNode {
	/*
	   构造测试树：
	         1
	        / \
	       2   3
	      /   / \
	     4   2   4
	        /
	       4
	   预期重复子树：
	     2    和    4
	    /
	   4
	*/
	root := &TreeNode{Val: 1}
	root.Left = &TreeNode{Val: 2}
	root.Right = &TreeNode{Val: 3}
	root.Left.Left = &TreeNode{Val: 4}
	root.Right.Left = &TreeNode{Val: 2}
	root.Right.Right = &TreeNode{Val: 4}
	root.Right.Left.Left = &TreeNode{Val: 4}
	return root
}

// 辅助函数：打印树的结构（用于验证结果）
func printTree(node *TreeNode, prefix string) {
	if node == nil {
		return
	}
	fmt.Printf("%s%d\n", prefix, node.Val)
	printTree(node.Left, prefix+"  ")
	printTree(node.Right, prefix+"  ")
}

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
// 构建树:
//       2
//      / \
//     1   11
//    /   /
//   11   1
func findDuplicateSubtrees(root *TreeNode) []*TreeNode {
	keyTocount := make(map[string]int, 0)
	res := []*TreeNode{}
	var dfs func(root *TreeNode) string
	dfs = func(root *TreeNode) string {
		if root == nil {
			return " "
		}
		//转换成string 根左右
		var key string = ""
		key = strconv.Itoa(root.Val)
		key = key + dfs(root.Left)
		key = key + dfs(root.Right)
		keyTocount[key]++
		if keyTocount[key] == 2 {
			res = append(res, root)
		}
		return key
	}
	dfs(root)
	return res
}

func checkValidString(s string) bool {
	n := len(s)
	// 创建二维动态规划数组
	f := make([][]bool, n+1)
	for i := range f {
		f[i] = make([]bool, n+1)
	}

	// 初始化
	f[0][0] = true

	// 动态规划
	for i := 1; i <= n; i++ {
		c := s[i-1]
		for j := 0; j <= i; j++ {
			if c == '(' {
				if j-1 >= 0 {
					f[i][j] = f[i-1][j-1]
				}
			} else if c == ')' {
				if j+1 <= i {
					f[i][j] = f[i-1][j+1]
				}
			} else { // c == '*'
				//前i个字符与j个右括号是否构成合法字符串
				f[i][j] = f[i-1][j]
				if j-1 >= 0 {
					f[i][j] = f[i][j] || f[i-1][j-1]
				}
				if j+1 <= i {
					f[i][j] = f[i][j] || f[i-1][j+1]
				}
			}
		}
	}

	return f[n][0]
}
func main() {
	//	// 测试用例: [2,1,11,11,null,1]
	//	fmt.Println("=== 测试用例 [2,1,11,11,null,1] ===")
	//
	//	// 构建树:
	//	//       2
	//	//      / \
	//	//     1   11
	//	//    /   /
	//	//   11   1
	//	root := &TreeNode{Val: 2}
	//	root.Left = &TreeNode{Val: 1}
	//	root.Right = &TreeNode{Val: 11}
	//	root.Left.Left = &TreeNode{Val: 11}
	//	root.Right.Left = &TreeNode{Val: 1}
	//
	//	result := findDuplicateSubtrees(root)
	//	fmt.Printf("结果: %v\n", result)
	//	fmt.Printf("找到 %d 个重复子树\n", len(result))
	//
	//	// 打印每个重复子树的根节点值
	//	for i, node := range result {
	//		fmt.Printf("重复子树 %d: 根节点值 = %d\n", i+1, node.Val)
	//	}
	//
	//	// 验证序列化结果
	//	fmt.Println("\n=== 序列化验证 ===")
	//	var serialize func(node *TreeNode) string
	//	serialize = func(node *TreeNode) string {
	//		if node == nil {
	//			return "#"
	//		}
	//		return strings.Join([]string{
	//			strconv.Itoa(node.Val),
	//			serialize(node.Left),
	//			serialize(node.Right),
	//		}, ",")
	//	}
	//
	//	fmt.Printf("节点11(左): %s\n", serialize(root.Left.Left))
	//	fmt.Printf("节点1(右): %s\n", serialize(root.Right.Left))
	//}

	// 运行测试：go run main.go
	//func main() {
	//	c := Constructor()
	//	c.Insert("baa")
	//	fmt.Println(c.Search("baa"))
	//	fmt.Println(c.Search("aa"))
	//}

	fmt.Println(checkValidString("(*))"))
}
