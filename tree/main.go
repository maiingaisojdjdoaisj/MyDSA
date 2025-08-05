package main

import "fmt"

type BinaryNode struct {
	Val         int
	Left, Right *BinaryNode
}

func BuildBinaryTrees(arr []interface{}) *BinaryNode {
	if len(arr) == 0 || arr[0] == nil {
		return nil
	}
	root := &BinaryNode{Val: arr[0].(int)}
	i := 1
	queue := []*BinaryNode{root}
	for len(queue) > 0 && i < len(arr) {
		node := queue[0]
		queue = queue[1:]
		if i < len(arr) && arr[i] != nil {
			node.Left = &BinaryNode{Val: arr[i].(int)}
			queue = append(queue, node.Left)
		}
		i++
		if i < len(arr) && arr[i] != nil {
			node.Right = &BinaryNode{Val: arr[i].(int)}
			queue = append(queue, node.Right)
		}
		i++
	}
	return root
}

func pathSum(root *BinaryNode, targetSum int) [][]int {
	path := make([]int, 0)
	res := make([][]int, 0)
	var dfs func(node *BinaryNode, sum int)
	dfs = func(node *BinaryNode, sum int) {
		if sum == targetSum {
			res = append(res, path)
			return
		}
		if sum > targetSum {
			return
		}
		if node == nil {
			return
		}
		path = append(path, node.Val)
		dfs(node.Left, sum+node.Val)
		dfs(node.Right, sum+node.Val)
		path = path[:len(path)-1]
	}
	dfs(root, 0)
	return res
}
func main() {
	//BT := []interface{}{5, 4, 8, 11, nil, 13, 4, 7, 2, nil, nil, 5, 1}
	//root := BuildBinaryTrees(BT)
	//res := pathSum(root, 22)
	//fmt.Println(res)
	fmt.Println()

}
