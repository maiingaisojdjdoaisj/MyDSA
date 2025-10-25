package main

import (
	"fmt"
	"math/rand"
)

// 给定一个字符串 s ，请你找出其中不含有重复字符的 最长 子串 的长度。
//
// 示例 1:
//
// 输入: s = "abcabcbb"
// 输出: 3
// 解释: 因为无重复字符的最长子串是 "abc"，所以其长度为 3
func sortArray(nums []int) []int {
	maxNum := 0
	for i := 0; i < len(nums); i++ {
		if nums[i] > maxNum {
			maxNum = nums[i]
		}
	}
	//0表示个位数 1表示十位数 2表示百位数 ...
	//bucket的长度表试该位的0到10
	for j := 0; j < len(Itoa(maxNum)); j++ {
		bucket := make([][]int, 10)
		for i := 0; i < len(nums); i++ {
			n := nums[i] / pow(10, j) % 10
			bucket[n] = append(bucket[n], nums[i])
		}
		state := 0
		for row := 0; row < len(bucket); row++ {
			for col := 0; col < len(bucket[row]); col++ {
				nums[state] = bucket[row][col]
				state++
			}
		}
	}
	return nums

}

func pow(x int, y int) int {
	res := 1
	for y > 0 {
		if y&1 == 1 {
			res = res * x
		}
		y = y >> 1
		x = x * x
	}
	return res
}

func Itoa(x int) string {
	s := ""
	for x != 0 {
		y := x % 10
		s = s + fmt.Sprintf("%s", y)
		x = x / 10
	}
	return s
}

type MedianFinder struct {
	left  *heap //最大堆
	right *heap //最小堆
}

func Const() MedianFinder {
	return MedianFinder{left: &heap{}, right: &heap{}}
}

func (this *MedianFinder) AddNum(num int) {
	if this.left.len == this.right.len {
		//先加入到right重新洗出最小值
		this.right.Hpush(num)
		this.left.Hpush(-this.right.Hpop())
	} else {
		//先加入到left重新洗出最大值
		this.left.Hpush(-num)
		this.right.Hpush(-this.left.Hpop())
	}
}

func (this *MedianFinder) FindMedian() float64 {
	if this.left.len != this.right.len {
		return float64(-this.left.data[0])
	}
	return float64(this.right.data[0]-this.left.data[0]) / 2.0
}

// 最小堆
type heap struct {
	data []int
	len  int
}

func (h *heap) Append(v int) {
	h.data = append(h.data, v)
	h.len += 1
}

func (h *heap) Pop() int {
	v := h.data[h.len-1]
	h.data = h.data[:h.len-1]
	h.len -= 1
	return v
}

func (h *heap) swap(i, j int) {
	h.data[i], h.data[j] = h.data[j], h.data[i]
}

func (h *heap) Hpush(v int) {
	h.Append(v)
	h.up(h.len - 1)
}

func (h *heap) Hpop() int {
	h.swap(0, h.len-1)
	v := h.Pop()
	h.down(0, h.len)
	return v
}

func (h *heap) up(i int) {
	for {
		parent := (i - 1) / 2
		if parent == i || h.data[parent] < h.data[i] {
			break
		}
		h.swap(parent, i)
		i = parent
	}
}

func (h *heap) down(i int, n int) {
	for {
		chirld := i*2 + 1
		if chirld >= n {
			break
		}
		reverse := chirld
		if right := chirld + 1; right < n && h.data[right] < h.data[chirld] {
			reverse = right
		}
		if reverse < n || h.data[reverse] >= h.data[i] {
			break
		}
		h.swap(reverse, i)
		i = reverse
	}
}
func main() {
	//mf := Const()
	//
	//// 测试用例: [6,10,2,6,5,0,6,3,1,0,0]
	//operations := []string{"addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian",
	//	"addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian",
	//	"addNum", "findMedian", "addNum", "findMedian", "addNum", "findMedian",
	//	"addNum", "findMedian", "addNum", "findMedian"}
	//values := []int{6, 0, 10, 0, 2, 0, 6, 0, 5, 0, 0, 0, 6, 0, 3, 0, 1, 0, 0, 0, 0, 0}
	//res := []float64{}
	//// 执行操作
	//for i, op := range operations {
	//	if op == "addNum" {
	//		mf.AddNum(values[i])
	//		fmt.Printf("添加数字: %d\n", values[i])
	//	} else {
	//		median := mf.FindMedian()
	//		res = append(res, median)
	//	}
	//}
	//fmt.Println(res)
	//[null,null,6.00000,null,8.00000,null,6.00000,null,6.00000,null,6.00000,null,5.50000,null,6.00000,null,5.50000,null,5.00000,null,4.00000,null,3.00000]
	fmt.Println(rand.Float64())
}
