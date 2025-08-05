package main

import "fmt"

func canFinish(numCourses int, prerequisites [][]int) []int {
	//使用索引为出度值 值为入度值切片
	g := make([][]int, numCourses)
	//以索引为入度值 值为入度值可以完成多少课程
	indeg := make([]int, numCourses)
	//入度值完成课程为0的
	queue := make([]int, 0)
	res := make([]int, 0)
	//构造数组
	for _, p := range prerequisites {
		g[p[1]] = append(g[p[1]], p[0])
		indeg[p[0]] += 1
	}
	//将入度值完成课程次数为0的值加入队列
	for i := range indeg {
		if indeg[i] == 0 {
			queue = append(queue, i)
		}
	}
	for len(queue) > 0 {
		t := queue[0]
		queue = queue[1:]
		res = append(res, t)
		for _, v := range g[t] {
			indeg[v] -= 1
			if indeg[v] == 0 {
				queue = append(queue, v)
			}
		}
	}
	//if numCourses==len(res){
	//	return true
	//}
	//return false
	return res
}

func main() {
	fmt.Println(canFinish(5, [][]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {0, 4}, {3, 2}}))
}
