package heapPractices

import (
	_ "container/heap"
	_ "container/list"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

type hpInterface interface {
	GetLen() int
	ValidLess(i, j int) bool
	AddNum(i *ListNode)
	Swap(i, j int)
	Pop() *ListNode
}

type hp []*ListNode

func (h *hp) GetLen() int {
	return len(*h)
}

// 这里我们构造一个最小堆
func (h *hp) ValidLess(j int, i int) bool {
	return (*h)[j].Val < (*h)[i].Val
}

func (h *hp) AddNum(v *ListNode) {
	*h = append(*h, v)
}

func (h *hp) Swap(i, j int) {
	(*h)[i], (*h)[j] = (*h)[j], (*h)[i]
}

func (h *hp) Pop() *ListNode {
	node := (*h)[len(*h)-1]
	(*h) = (*h)[:len(*h)-1]
	return node
}

func up(hp hpInterface, i int) {
	for {
		parent := (i - 1) / 2
		if parent == i || !hp.ValidLess(i, parent) {
			break
		}
		hp.Swap(parent, i)
		i = parent
	}
}

func down(hp hpInterface, i0 int, n int) bool {
	//创建一个进行交换的值 这里返回一个bool值 可以判断是否进行了下沉
	ri := i0
	for {
		leftState := ri*2 + 1
		//就是当左节点恰好为最后一个元素的时候其实是不需要交换的 因为这里最后一个元素是被交换了的
		if leftState >= n {
			break
		}
		reverseI := leftState
		//判断左右节点那个小
		if rightState := leftState + 1; rightState < n && hp.ValidLess(rightState, leftState) {
			reverseI = rightState
		}
		//已经选后左右的最小值了 进行父子节点间的判断
		if hp.ValidLess(leftState, ri) {
			break
		}
		hp.Swap(ri, reverseI)
		ri = reverseI
	}
	return ri > i0
}

func Init(h hpInterface) {
	n := h.GetLen()
	//初始化一个堆 判断每个节点是否需要下沉
	for j := (n - 2) / 2; j >= 0; j-- {
		down(h, j, n)
	}
}

func pop(h hpInterface) *ListNode {
	//取出堆顶的元素 可以将堆顶和堆末尾进行交换
	n := h.GetLen()
	h.Swap(n-1, 0)
	//维护堆顶 这里有个n-1的边界问题 就是当左节点恰好为最后一个元素的时候其实是不需要交换的 因为这里最后一个元素是被交换了的
	down(h, 0, n-1)
	return h.Pop()
}

func push(hp hpInterface, v *ListNode) {
	hp.AddNum(v)
	//添加的数据是在末尾 所以需要判断是否要上浮
	n := hp.GetLen()
	up(hp, n-1)
}

func mergeKLists(lists []*ListNode) *ListNode {
	h := hp{}
	for _, head := range lists {
		if head != nil {
			h = append(h, head)
		}
	}
	Init(&h)
	dummy := &ListNode{}
	cur := dummy
	for len(h) > 0 {
		//每次取出都拼接上去 自动维护最小堆
		node := pop(&h)
		if node.Next != nil {
			push(&h, node)
		}
		cur.Next = node
		cur = cur.Next
	}
	return dummy.Next
}
