package main

import "fmt"

//模幂运算 使用二进制算法 (x^y)%p=k  x^y=2^a+2^b  y=10010(二进制表示) a=4 b=1

//当y&1==1时 在二进制中1001...后面的数与res相乘

// (x×y)%p=[(x%p)×(y%p)]%p 任何中间结果都可以取模
func power(x int, y int, p int) int {
	res := 1
	x = x % p
	if x == 0 {
		return x
	}
	for y > 0 {
		if y&1 == 1 {
			res = (res * x) % p
		}
		y = y >> 1 //y/=2
		x = (x * x) % p
	}
	return res
}

func main() {
	//res := power(2, 5, 13)
	//fmt.Println(res)
	res_1 := sqaure(2, 5)
	fmt.Println(res_1)

}

//func sqaure(x int, y int) int {
//	res := 1
//	for y > 0 {
//		if y&1 == 1 { //为奇数
//			res = res * x
//		}
//		y = y >> 1
//		x = x * x
//	}
//	return res
//}
