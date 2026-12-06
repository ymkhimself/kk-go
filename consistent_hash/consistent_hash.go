package consistent_hash

import (
	"hash/crc32"
	"slices"
	"strconv"
)

/**
实现一致性哈希算法
*/

type Map struct {
	hashMap  map[uint32]string
	keys     []uint32 // 排序好的节点的key
	replicas int      // rehash 的次数，用来生成虚拟节点
}

func NewMap(replicas int) *Map {
	return &Map{hashMap: make(map[uint32]string), replicas: replicas}
}

func (m *Map) Get(key string) string {
	hash := crc32.ChecksumIEEE
	val := hash([]byte(key))
	idx, _ := slices.BinarySearch(m.keys, val)
	if idx == len(m.keys) {
		idx = 0
	}
	return m.hashMap[m.keys[idx]]
}

func (m *Map) Add(keys ...string) {
	hash := crc32.ChecksumIEEE
	for _, key := range keys {
		for i := 1; i <= m.replicas; i++ {
			val := hash([]byte(key + strconv.Itoa(i)))
			m.hashMap[val] = key
			m.keys = append(m.keys, val)
		}
	}

	slices.Sort(m.keys)

}
