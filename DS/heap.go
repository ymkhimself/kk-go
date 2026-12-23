package DS

import "sort"

// 用Golang快速实现一个int heap
type hp struct {
	sort.IntSlice // 匿名嵌入 不是字段，其方法会提升到外层结构体
}

// 选择性写，自定义大小堆
func (h hp) Less(i, j int) bool { return h.IntSlice[i] < h.IntSlice[j] }

func (h *hp) Push(x any) {
	h.IntSlice = append(h.IntSlice, x.(int))
}

func (h *hp) Pop() any {
	old := h.IntSlice
	n := len(old)
	x := old[n-1]
	h.IntSlice = old[:n-1]
	return x
}

func testHeap() {

}