package main

import "fmt"

// 实现o(nlog(logn))的算法寻找小于等于n的质数
func SieveOfEratosthenesSieveOfEratosthenes(n int) {
	prime := make([]bool, n+1)
	for i := 0; i <= n; i++ {
		prime[i] = true
	}
	p := 2
	for p*p <= n {
		if prime[p] {
			for j := p * p; j <= n; j += p {
				prime[j] = false
			}
		}
		p += 1
	}
	for i := 1; i < n+1; i++ {
		if prime[i] {
			fmt.Printf("%d\t", i)
		}
	}
}

func main() {
	SieveOfEratosthenesSieveOfEratosthenes(50)
}
