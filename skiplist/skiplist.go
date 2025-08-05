package main

import (
	"fmt"
	"math/rand"
)

// 节点层级的生成可以简化成 maxlevel=16 每0.25的概率生成level
const (
	maxlevel = 16
	p        = 0.25 //每0.25的概率level++
)

type node struct {
	val  int
	next []*node
}

type Skiplist struct {
	level int //head的当前层级 即最高的层级
	head  *node
	size  int //skip的长度
}

func Constructor() Skiplist {
	return Skiplist{
		head:  &node{next: make([]*node, maxlevel)},
		level: 1,
	}

}

func randlevel() int {
	var level int = 1
	for level < maxlevel && rand.Float64() < p {
		level++
	}
	return level
}

func (this *Skiplist) Search(target int) bool {
	move := this.head
	for level := this.level - 1; level >= 0; level-- {
		for move.next[level] != nil && move.next[level].val < target {
			move = move.next[level]
		}
		if move.next[level] != nil && move.next[level].val == target {
			return true
		}
	}
	return false
}

func (this *Skiplist) Add(num int) {
	Preupdate := make([]*node, maxlevel)
	//先找level层以下的
	move := this.head
	for level := this.level - 1; level >= 0; level-- {
		for move.next[level] != nil && move.next[level].val < num {
			//移动
			move = move.next[level]
		}
		Preupdate[level] = move
	}
	randlevel := randlevel()
	//比较大小
	if randlevel > this.level {
		for level := randlevel - 1; level > this.level; level-- {
			Preupdate[level] = this.head
		}
		this.level = randlevel
	}
	//插入操作
	newnode := &node{
		val:  num,
		next: make([]*node, maxlevel),
	}
	for level := 0; level < randlevel; level++ {
		newnode.next[level] = Preupdate[level].next[level]
		Preupdate[level].next[level] = newnode
	}
	this.size += 1
}

func (this *Skiplist) Erase(num int) bool {
	preErase := make([]*node, maxlevel)
	move := this.head
	for level := this.level - 1; level >= 0; level-- {
		for move.next[level] != nil && move.next[level].val < num {
			move = move.next[level]
		}
		preErase[level] = move
	}
	target := move.next[0] //如果num存在 则target.vak就是num
	if target != nil && target.val == num {
		for level := 0; level < this.level; level++ {
			if preErase[level].next[level] != target {
				break
			}
			preErase[level].next[level] = target.next[level]
		}
		this.size -= 1
		return true
	}
	return false
}

func main() {
	sl := Constructor()
	sl.Add(3)
	sl.Add(6)
	sl.Add(7)
	sl.Add(9)

	fmt.Println(sl.Search(6)) // true
	sl.Erase(6)
	fmt.Println(sl.Search(6)) // false
}
