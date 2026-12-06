package rate_limit_algorithm

import (
	"sync"
	"sync/atomic"
	"time"
)

/**
固定窗口计数
固定一个时间段里面可以通过的请求数，到时间就重置，他的状态时离散的，阶梯式的。前两个桶是平滑的
固定窗口计数器有个问题就是，边界上的双倍突发，比如1s可以通过10个请求，那么第一秒的后半秒过去10个请求，第二秒的前半秒过去10个请求，
那么边界前后过去了20个请求，双倍的

分布式场景的话，用redis + lua 定义好key，直接计数就行了ttl来维护时间窗口

*/

// channel+ticker
type FixedWindowLimiter struct {
	mutex      sync.Mutex
	windowSize int64
	interval   time.Duration
	count      int64
	stop       chan struct{}
	once       sync.Once
	closed     atomic.Bool // 标志这个计数结束了
}

func NewFixedWindowLimiter(interval time.Duration, windowSize int64) *FixedWindowLimiter {

	if interval <= 0 {
		panic("interval must be > 0")
	}
	if windowSize <= 0 {
		panic("windowSize must be > 0")
	}

	f := &FixedWindowLimiter{interval: interval, windowSize: windowSize}
	go func() {
		ticker := time.NewTicker(f.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				f.mutex.Lock()
				f.count = 0
				f.mutex.Unlock()
			case <-f.stop:

				return
			}
		}

	}()

	return f
}

func (l *FixedWindowLimiter) Allow() bool {
	if l.closed.Load() {
		return false
	}
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.count >= l.windowSize {
		return false
	}
	l.count++
	return true
}

func (l *FixedWindowLimiter) Stop() {
	l.once.Do(func() {
		l.closed.Store(true)
		close(l.stop)
	})
}

type FixedWindowLimiter2 struct {
	windowSize  int64
	interval    time.Duration
	count       int64
	mutex       sync.Mutex
	windowStart time.Time
}

func NewFixedWindowLimiter2(interval time.Duration, windowSize int64) *FixedWindowLimiter2 {
	return &FixedWindowLimiter2{
		windowSize:  windowSize,
		interval:    interval,
		count:       0,
		windowStart: time.Now(),
		mutex:       sync.Mutex{},
	}
}

func (l *FixedWindowLimiter2) Allow() bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	now := time.Now()
	if now.Sub(l.windowStart) >= l.interval {
		l.windowStart = now
		l.count = 0
	}
	if l.count >= l.windowSize {
		return false
	}
	return true
}
