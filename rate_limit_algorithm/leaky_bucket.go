package rate_limit_algorithm

import (
	"sync"
	"time"
)

/**
漏桶限流算法，原理就是有一个桶，遵循先进先出，按照固定的速率腾出桶的空间
核心参数：
1. 桶大小，就是队列的大小
2. 流出率，定义固定速率下，每秒处理多少请求

优点：队列大小有限，内存效率高
固定速率，适合需要稳定流出速率的场景

缺点:固定速率也是缺点，突发流量应对不好。
*/

// 实现1, 调用时再计算
type LeakyBucketLimiter struct {
	last     time.Time
	water    float64
	capacity float64
	rate     float64
	mutex    sync.Mutex
}

func NewLeakyBucketLimiter(rate, capacity float64) *LeakyBucketLimiter {
	return &LeakyBucketLimiter{
		rate:     rate,
		capacity: capacity,
		last:     time.Now(),
	}
}

func (b *LeakyBucketLimiter) Allow() bool {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	now := time.Now()
	// 先漏掉水量然后再加
	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.water -= elapsed * b.rate
		if b.water < 0 {
			b.water = 0
		}
		b.last = now
	}
	if b.water+1 <= b.capacity {
		b.water++
		return true
	}
	return false
}


// 用channel+ticker 也可以实现
type LeakyBucketQueue struct {
	ch   chan struct{} // 队列 代表桶
	stop chan struct{} // 用来关闭
	once sync.Once     // 控制关闭次数，避免重复关闭就panic了
}

func NewLeakyBucketQueue(capacity int, internal time.Duration) *LeakyBucketQueue {
	b := &LeakyBucketQueue{ch: make(chan struct{}, capacity), stop: make(chan struct{})}
	go func() {
		ticker := time.NewTicker(internal)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				select {
				case b.ch <- struct{}{}: // 漏出来一个
				default:
				}

			case <-b.stop:
				return
			}
		}
	}()

	return b
}

func (b *LeakyBucketQueue) Allow() bool {
	select {
	case b.ch <- struct{}{}:
		return true
	default:
		return false
	}
}

func (b *LeakyBucketQueue) Stop() {
	b.once.Do(func() {
		close(b.stop)
	})
}

/**
如果是分布式+维度 就用redis+lua
 */