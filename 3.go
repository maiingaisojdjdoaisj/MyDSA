package main

import "fmt"

type item struct {
	value    string
	priority int
	index    int
}

type PriorityHeap []*item

func (pH PriorityHeap) Len() int {
	return len(pH)
}

func (pH PriorityHeap) swap(i, j int) {
	pH[i], pH[j] = pH[j], pH[i]
	pH[i].index = j
	pH[j].index = i
}

func (pH PriorityHeap) Less(i, j int) bool {
	if pH[i].priority == pH[j].priority {
		return pH[i].value < pH[j].value
	}
	return pH[i].priority > pH[j].priority
}

func (pH *PriorityHeap) up(i int) {
	for {
		parent := (i - 1) / 2
		if parent >= 0 || !pH.Less(i, parent) {
			break
		}
		pH.swap(i, parent)
		i = parent
	}
}

func (pH *PriorityHeap) down(i int, n int) {
	for {
		left := i*2 + 1
		if left >= n {
			break
		}
		reverse := left
		if right := left + 1; right >= pH.Len() && !pH.Less(left, right) {
			reverse = right
		}
		if !pH.Less(reverse, i) {
			break
		}
		pH.swap(reverse, i)
		i = reverse
	}
}

func (pH *PriorityHeap) Push(v *item) {
	(*pH) = append((*pH), v)
	pH.up(pH.Len() - 1)
}

func (pH *PriorityHeap) Pop() *item {
	pH.swap(0, pH.Len()-1)
	pH.down(0, pH.Len()-1)
	v := (*pH)[pH.Len()-1]
	*pH = (*pH)[:pH.Len()-1]
	return v
}

func topKFrequent(words []string, k int) []string {
	CountMap := make(map[string]int, 0)
	for i := range words {
		CountMap[words[i]] += 1
	}
	i := 0
	var ph PriorityHeap
	for k, v := range CountMap {
		vItem := &item{
			value:    k,
			priority: v,
			index:    i,
		}
		ph.Push(vItem)
		i += 1
	}
	res := []string{}
	for k > 0 {
		res = append(res, ph.Pop().value)
		k -= 1
	}
	return res
}
func findAnagrams(s string, p string) []int {
	cntP := [26]int{}
	cntS := [26]int{}
	for _, v := range p {
		cntP[v-'a'] += 1
	}
	res := make([]int, 0)
	for right, c := range s {
		cntS[c-'a'] += 1
		left := right - len(p) + 1
		if left < 0 {
			continue
		}
		if cntP == cntS {
			res = append(res, left)
		}
		cntP[s[left]-'a'] -= 1
	}
	return res
}
func change(amount int, coins []int) int {
	n := len(coins)
	memo := make([][]int, n)
	for i := 0; i < n; i++ {
		memo[i] = make([]int, amount+1)
		for j := 0; j < amount+1; j++ {
			memo[i][j] = -1
		}
	}
	var dfs func(i int, c int) int
	dfs = func(i int, c int) (res int) {
		if i < 0 {
			if c == 0 {
				return 1
			} else {
				return
			}
		}
		p := &memo[i][c]
		if *p != -1 {
			return *p
		}
		defer func() { *p = res }()
		if c < coins[i] {
			return dfs(i-1, c)
		}
		return dfs(i, c-coins[i]) + dfs(i-1, c)
	}
	return dfs(n-1, amount)
}
func numDecodings(s string) int {
	n := len(s)
	s = " " + s
	dp := make([]int, n+1)
	dp[0] = 1
	for i := 1; i < n+1; i++ {
		a := int(s[i] - '0')
		b := int(s[i-1]-'0')*10 + int(s[i]-'0')
		if a <= 9 && a >= 1 {
			dp[i] = dp[i-1]
		}
		if b <= 26 && b >= 10 {
			dp[i] += dp[i-2]
		}
	}
	return dp[n]
}

func findKthNumber(n, k int) int {
	// 逐层统计 node 子树大小
	countSubtreeSize := func(node int) (size int) {
		left, right := node, node+1
		for left <= n {
			// 这一层的最小值是 left，最大值是 min(right, n+1) - 1
			size += min(right, n+1) - left
			left *= 10 // 继续，计算下一层
			right *= 10
		}
		return
	}

	node := 1
	k-- // 访问节点 node
	for k > 0 {
		size := countSubtreeSize(node)
		if size <= k { // 向右，跳过 node 子树
			node++    // 访问 node 右侧兄弟节点
			k -= size // 访问子树中的每个节点，以及新的 node 节点
		} else { // 向下，深入 node 子树
			node *= 10 // 访问 node 的第一个儿子
			k--        // 访问新的 node 节点
		}
	}
	return node
}

func isPalindrome(s string) bool {
	tmpS := ""
	i, n, tmp := 0, len(s), uint8(32)
	for i < n {
		if s[i] <= 'Z' && s[i] >= 'A' {
			tmpS += string(s[i] + tmp)
			i++
		} else if s[i] >= 'a' && s[i] <= 'z' {
			tmpS += string(s[i])
			i++
		} else {
			i++
		}
	}
	return VaildPal(tmpS)

}

func VaildPal(s string) bool {
	i, j := 0, len(s)-1
	for i < j {
		if s[i] == s[j] {
			i++
			j--
		} else {
			return false
		}
	}
	return true
}

func findDuplicates(nums []int) []int {
	ans := []int{}
	n := len(nums)

	for i := 0; i < n; i++ {
		t := nums[i]
		if t < 0 || t-1 == i {
			continue
		}
		if nums[t-1] == t {
			ans = append(ans, t)
			nums[i] *= -1
		} else {
			c := nums[t-1]
			nums[t-1] = t
			nums[i] = c
			i-- // 手动递减i以重新检查当前位置
		}
	}

	return ans
}
func removeElement(nums []int, val int) int {
	n := len(nums)
	start, end := 0, n-1
	for start < end {
		if nums[start] == val {
			for start < end && nums[start] != val {
				nums[start], nums[end] = nums[end], nums[start]
				end--
			}
		}
		start++
	}
	nums = nums[:end+1]
	return end + 1
}
func isAnagram(s string, t string) bool {
	ByteToCount := [26]int{}
	for i := range s {
		ByteToCount[int(s[i]-'a')] += 1
	}
	for j := range t {
		ByteToCount[int(s[j]-'a')] -= 1
	}
	for i := range ByteToCount {
		if ByteToCount[i] != 0 {
			return false
		}
	}
	return true
}
func isMatch(s string, p string) bool {
	n, m := len(s), len(p)
	dp := make([][]int, n+1)
	for i := 0; i < n+1; i++ {
		dp[i] = make([]int, m+1)
	}
	dp[0][0] = 1
	for i := 2; i < m+1; i += 2 {
		if dp[0][i-2] == 1 && p[i-1] == '*' {
			dp[0][i] = 1
		}
	}
	for i := 1; i < n+1; i++ {
		for j := 1; j < m+1; j++ {
			if p[j-1] == '*' && dp[i][j-2] == 1 || dp[i-1][j] == 1 && (s[i-1] == p[j-2] || p[j-2] == '.') {
				dp[i][j] = 1
			} else if dp[i-1][j-1] == 1 && (s[i-1] == p[j-1] || p[j-1] == '.') {
				dp[i][j] = 1
			}
		}
	}
	return dp[n][m] == 1
}
func removeDuplicates(s string) string {
	sByte := []byte(s)
	stack := []byte{}
	for i := 0; i < len(s); i++ {
		if len(stack) > 0 && sByte[i] == stack[len(stack)-1] {
			for len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		} else {
			stack = append(stack, sByte[i])
		}
	}
	return str(stack)
}

func str(s []byte) string {
	return string(s)
}

func main() {
	//fmt.Println(findDuplicates([]int{4, 3, 2, 7, 8, 2, 3, 1}))
	//words := []string{"the", "day", "is", "sunny", "the", "the", "the", "sunny", "is", "is"}
	//k := 4
	//fmt.Println(topKFrequent(words, k)) // Output: ["i", "love"]
	//fmt.Println(change(5, []int{1, 2, 5}))
	//fmt.Println(numDecodings("12"))
	//s := " " + "12"
	//a, b, d := s[0], s[1], '0'
	//c := int(a-'0')*10 + int(b-'0')
	//fmt.Println(c, d)
	//fmt.Println(findKthNumber(21, 5))
	//aByte, bRune := []byte{}, []rune{}
	//aByte = append(aByte, 'a')
	//bRune = append(bRune, 'b')
	//a := aByte[0]
	//b := bRune[1]
	//fmt.Println(a, b)
	//fmt.Println(removeElement([]int{3, 2, 2, 3}, 3))
	//fmt.Println(isAnagram("rat", "car"))
	//fmt.Println(isMatch("aa", "a"))
	fmt.Println(removeDuplicates("abbaca"))
}
