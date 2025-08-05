//Sherlock被难倒了。他有一个数组 ，他想知道是否存在一个此数组的非空子集，使得不存在任何数 x>1整除此子集的所有元素。
//
//输入格式
//第一行包含整数 ，测试数据的组数。每个测试数据包含一行代表 ，再接着一行包含  个空白分隔的整数。
//
//输出格式
//如果存在这样的子集，输出 YES，否则输出 NO。
//2
//3
//1 2 3
//2
//2 4
//YES
//NO

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

/*
 * Complete the 'solve' function below.
 *
 * The function is expected to return a STRING.
 * The function accepts INTEGER_ARRAY a as parameter.
 */

func solve(a []int32) string {
	// Write your code here
	res := make([][]int32, 0)
	path := make([]int32, 0)
	n := len(a)
	var dfs func(x int)
	dfs = func(x int) {
		if x == n {
			res = append(res, append([]int32{}, path...))
			return
		}
		for i := x; i < n; i++ {
			path = append(path, a[i])
			dfs(i + 1)
			path = path[:len(path)-1]
		}
	}
	dfs(0)
	for _, nums := range res {
		current := nums[0]
		for _, num := range nums[1:] {
			current = gcd(current, num)
		}
		if current != 1 {
			return "NO"
		}
	}
	return "YES"

}

func gcd(a, b int32) int32 {
	if b == 0 {
		return a
	}
	return gcd(b%a, a)
}

func main() {
	reader := bufio.NewReaderSize(os.Stdin, 16*1024*1024)

	stdout, err := os.Create(os.Getenv("OUTPUT_PATH"))
	checkError(err)

	defer stdout.Close()

	writer := bufio.NewWriterSize(stdout, 16*1024*1024)

	tTemp, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
	checkError(err)
	t := int32(tTemp)

	for tItr := 0; tItr < int(t); tItr++ {
		aCount, err := strconv.ParseInt(strings.TrimSpace(readLine(reader)), 10, 64)
		checkError(err)

		aTemp := strings.Split(strings.TrimSpace(readLine(reader)), " ")

		var a []int32

		for i := 0; i < int(aCount); i++ {
			aItemTemp, err := strconv.ParseInt(aTemp[i], 10, 64)
			checkError(err)
			aItem := int32(aItemTemp)
			a = append(a, aItem)
		}

		result := solve(a)

		fmt.Fprintf(writer, "%s\n", result)
	}

	writer.Flush()
}

func readLine(reader *bufio.Reader) string {
	str, _, err := reader.ReadLine()
	if err == io.EOF {
		return ""
	}

	return strings.TrimRight(string(str), "\r\n")
}

func checkError(err error) {
	if err != nil {
		panic(err)
	}
}
