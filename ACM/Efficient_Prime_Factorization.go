package main

import "fmt"

//高效的质因数分解

//试除法 这里我们用map存储数据 key:质数 val:次方

func primeSieve(n int) []int {
	primes := make([]bool, n+1)
	prime := make([]int, 0)
	for p := 2; p <= n; p++ {
		if !primes[p] {
			prime = append(prime, p)
			for i := p * p; i < n+1; i += p {
				primes[i] = true
			}
		}
	}
	return prime
}
func FactorizeWithPrimes(n int) map[int]int {
	primes := primeSieve(n)
	factorized := make(map[int]int, 0)
	for _, prime := range primes {
		if prime*prime > n {
			break
		}
		if n%prime == 0 {
			factorized[prime]++
			n /= prime
		}

	}
	//添加最后一个数
	if n > 1 {
		factorized[n]++
	}
	return factorized
}

//筛选法

var (
	maxLen    = 10001
	minprimes = make([]int, maxLen+1)
)

func sieveMinPrimes(n int) []int {
	for i := 0; i < maxLen+1; i++ {
		minprimes[i] = 1
	}
	minprimes[0] = 0
	for i := 2; i < maxLen; i++ {
		if minprimes[i] == 1 {
			for j := i; j < maxLen+1; j += i {
				if minprimes[j] == 1 {
					minprimes[j] = i
				}
			}
		}
	}
	return minprimes
}

func getFactorization(n int) []int {
	spf := sieveMinPrimes(n)
	res := make([]int, 0)
	for n != 1 {
		res = append(res, spf[n])
		n /= spf[n]
	}
	return res
}

func main() {
	primes := make(map[int]int, 0)
	primes = FactorizeWithPrimes(30)
	s := "30="
	for key, v := range primes {
		s = s + fmt.Sprintf("%d^%d*", key, v)
	}
	fmt.Println(s[:len(s)-1])

	fmt.Println("---------------------")

	res := getFactorization(30)
	s2 := "30="
	for _, v := range res {
		s2 = s2 + fmt.Sprintf("%d*", v)
	}
	fmt.Println(s2[:len(s2)-1])
}
