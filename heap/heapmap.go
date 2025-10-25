package heapPractices

func topKFrequent(nums []int, k int) []int {
	heapmap := Newheapmap(nums)

}

// 创建一个以num出现次数排序的堆
type heapmap struct {
	heap       []int
	numTocount map[int]int
}

func (hm heapmap) getheaplen() int {
	return len(hm.heap)
}
func downforheapmap(hm *heapmap, nums []int, i int, n int) {
	for {
		left := i*2 + 1
		if left >= n {
			break
		}
		reverse := left
		if right := left + 1; right < n && hm.numTocount[nums[right]] > hm.numTocount[nums[left]] {
			reverse = right
		}
		if hm.numTocount[nums[reverse]] < hm.numTocount[nums[i]] {
			break
		}
		hm.heap[reverse], hm.heap[i] = hm.heap[i], hm.heap[reverse]
		i = reverse
	}
}

func (hm *heapmap) heapify() {
	n := hm.getheaplen()
	for i := n/2 - 1; i >= 0; i-- {
		downforheapmap(hm, (*hm).heap, i, n)
	}
}

func (hm *heapmap) pop() int {
	n := hm.getheaplen()
	hm.heap[0], hm.heap[n-1] = hm.heap[n-1], hm.heap[0]
	downforheapmap(hm, hm.heap, 0, n-1)
	v := hm.heap[n-1]
	hm.heap = hm.heap[0 : n-1]
	return v
}

func Newheapmap(nums []int) *heapmap {
	heapmap := &heapmap{heap: nums}
	for i := 0; i < len(nums); i++ {
		heapmap.numTocount[nums[i]] += 1
	}
	heapmap.heapify()
	return heapmap
}
