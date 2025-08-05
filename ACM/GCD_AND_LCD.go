package main

import "fmt"

func findGCD(a int, b int) int {
	if a == 0 {
		return b
	}
	return findGCD(b%a, b)
}

func main() {
	x := 15
	y := 35
	fmt.Println(findGCD(x, y))
}
