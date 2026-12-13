package main

import (
	"container/list"
	"sync"
)

/**
 * 实现lru缓存淘汰算法,map+双向链表
 */

type LruCache struct {
	capacity int // 容量
	cache    map[string]*list.Element
	ll       *list.List
	mu       sync.Mutex
}

type entry struct {
	key   string
	value interface{}
}

func NewLruCache(capacity int) *LruCache {
	return &LruCache{
		capacity: capacity,
		cache:    map[string]*list.Element{},
		ll:       list.New(),
	}
}

func (c *LruCache) Get(key string) (interface{}, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if elem, ok := c.cache[key]; ok {
		c.ll.MoveToFront(elem)

		return elem.Value.(*entry).value, true
	}
	return nil, false
}

func (c *LruCache) Put(key string, val interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// 如果已经存在了，更新并放到前面
	if elem, ok := c.cache[key]; ok {

		elem.Value.(*entry).value = val
		c.ll.MoveToFront(elem)
		return
	}
	// 要插入，先看容量
	if c.ll.Len() >= c.capacity {
		b := c.ll.Back()
		delete(c.cache, b.Value.(*entry).key)
		c.ll.Remove(b)
	}
	elem := c.ll.PushFront(&entry{key: key, value: val})
	c.cache[key] = elem

}
