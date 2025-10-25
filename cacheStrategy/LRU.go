package cacheStrategy

import "container/list"

type entry struct {
	key int
	val int
}

type LRUCache struct {
	capacity  int
	keyToNode map[int]*list.Element
	data      *list.List
	len       int
}

func Constructor(capacity int) LRUCache {
	return LRUCache{capacity: capacity, keyToNode: make(map[int]*list.Element), data: list.New(), len: 0}
}

func (this *LRUCache) Get(key int) int {
	node, exists := this.keyToNode[key]
	if exists {
		this.data.MoveToFront(node)
		return node.Value.(*entry).val
	}
	return -1

}

func (this *LRUCache) Put(key int, value int) {
	node, exists := this.keyToNode[key]
	//假如存在直接修改
	if exists {
		node.Value = &entry{key, value}
		this.data.MoveToFront(node)
		return
	}
	//不存在 添加
	//先判断是否超出容器
	this.keyToNode[key] = this.data.PushFront(&entry{key, value})
	if this.data.Len() > this.capacity {
		delete(this.keyToNode, this.data.Remove(this.data.Back()).(*entry).key)
	}
	return

}
