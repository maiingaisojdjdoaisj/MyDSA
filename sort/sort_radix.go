package main

import (
	"fmt"
)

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
