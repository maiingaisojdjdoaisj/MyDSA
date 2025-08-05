package main

import "fmt"

//思路:
//从[1,x]返回找第n个丑数
//假设a=2 b=3 假设x=7
//x/a="a在[1,x]区间的丑数个数" x/b="b在[1,x]区间的丑数个数"
//a:2,4,6 b:3,6 则刚好n=p(a|b)=p(a)+p(b)-p(a&b)
//类比:
//两个集合的交集是有两部分重叠的地方 而三个集合的交集是有三部分重叠的地方

//p(a|b|c)=p(a)+p(b)+p(c)-p(a&b)-p(a&c)-p(c&b)+p(a&b&c)

func nthUglyNumber(n int, a int, b int, c int) int {
	//求a,b,c之间的交集
	l1 := lcm([]int{a, b})
	l2 := lcm([]int{a, c})
	l3 := lcm([]int{c, b})
	l4 := lcm([]int{a, l3})
	left, right := 1, 20
	var cal func(x int) bool
	cal = func(x int) bool {
		cnt := x/a + x/b + x/c - x/l1 - x/l2 - x/l3 + x/l4
		return cnt > n
	}
	for left <= right {
		mid := (left + right) >> 1
		if cal(mid) {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}
	return right
}

func sqaure(x int, y int) int {
	res := 1
	for y > 0 {
		if y&1 == 1 { //为奇数
			res = res * x
		}
		y = y >> 1
		x = x * x
	}
	return res
}

func gcdforLCM(a int, b int) int {
	if a == 0 {
		return b
	}
	return gcdforLCM(b%a, a)
}

func gcdNums(nums []int) int {
	current := nums[0]
	for _, num := range nums[1:] {
		current = gcdforLCM(current, num)
	}
	return current
}

func lcm(nums []int) int {
	gcd := gcdNums(nums)
	res := 1
	for _, num := range nums {
		res *= num
	}
	return res / gcd
}

func main() {
	res := nthUglyNumber(4, 2, 3, 4)
	fmt.Println(res)
}
