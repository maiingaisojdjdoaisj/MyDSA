package main

import "fmt"

type Node struct {
	son [26]*Node
	end bool
}

type Trie struct {
	root *Node
}

func Constructor() Trie {
	return Trie{&Node{}}
}

func (t Trie) Insert(word string) {
	//内存地址类型 cur为中间替代值
	cur := t.root
	for _, c := range word {
		c -= 'a'
		if cur.son[c] == nil {
			cur.son[c] = &Node{}
		}
		//cur为中间替代值 cur指向root.son[c] (root指的是上一个节点)
		cur = cur.son[c]
	}
	cur.end = true
}

func (t Trie) find(word string) int {
	cur := t.root
	for _, c := range word {
		c -= 'a'
		if cur.son[c] == nil {
			return 0
		}
		cur = cur.son[c]
	}
	if cur.end {
		return 2
	}
	return 1
}

func (t Trie) Search(word string) bool {
	return t.find(word) == 2
}

func (t Trie) StartsWith(prefix string) bool {
	return t.find(prefix) != 0
}

func main() {
	c := Constructor()
	c.Insert("baa")
	fmt.Println(c.Search("baa"))
	fmt.Println(c.Search("aa"))
}
