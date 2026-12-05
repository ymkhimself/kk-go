package rate_limit_algorithm

import (
	"sync"
	"time"
)

/*
*
令牌桶限流算法，原理是把令牌按照一定速率填充进桶里，请求过来的时候来拿一个令牌，请求就通过了，如果没有令牌，请求就被block了
核心参数：桶大小  令牌补充的速率

优点：
1. 允许突发流量
2. 实现简单

缺点：
1. 低速率下精度有问题
2. 限流比较固定，不是自适应限流。
比较考验你对于两个核心参数的配置。


分布式场景下+针对用户或者复合维度限流限流：
redis+lua，用户信息或者符合维度信息组成一个key，每一个key对应一个桶
关注几个问题：
每一个用户有一个hash，用户多了不行，设置ttl,不活跃的用户就把他的桶清理了，再加上LRU。
要用lua脚本，因为redis只保证单条指令原子， 读令牌 → 算补充 → 判断 → 扣减 → 写回 这种多步操作就用lua脚本实现。


以下是一个简单的实现
*/
type TokenBucketLimiter struct {
	rate     float64
	capacity float64
	tokens   float64
	last     time.Time // 上次补充的时间 用于懒加载令牌
	mutex    sync.Mutex
}

func (tl *TokenBucketLimiter) Init(rate float64, capacity float64) {
	tl.rate = rate
	tl.capacity = capacity
	tl.tokens = capacity
	tl.mutex = sync.Mutex{}
	tl.last = time.Now()
}

func (tl *TokenBucketLimiter) Allow() bool {
	tl.mutex.Lock()
	defer tl.mutex.Unlock()
	now := time.Now()
	elapsed := now.Sub(tl.last).Seconds()
	tl.tokens += elapsed * tl.rate
	if tl.tokens > tl.capacity {
		tl.tokens = tl.capacity
	}
	tl.last = now
	if tl.tokens > 0 {
		tl.tokens--
		return true
	}
	return false
}