package rate_limit_algorithm

import (
	"sync"
	"time"
)

/**
滑动窗口技计数器和滑动窗口日志听起来很像，但是区别听到，滑动窗口日志要记录每一条请求时间戳，精确控制时间窗口内的请求数量，但是滑动窗口计数器的话，
使用近似的方法
滑动窗口计数器怎么实现呢：
当前窗口内请求数量+上一窗口请求数量*重叠比例
比如当前窗口已经过去了0.3秒，上一个窗口5个请求，这个窗口已经3个请求了，我们近似地计算 5 * 0.3 + 3 近似为6，如果我要求1秒不到7个请求，
那么这时候可以进来一个请求了


redis+lua可以实现，key对应地value里面记录两个count，用lua逻辑去拿redis服务端时间，去计算。


补充：滑动窗口日志：使用zset来实现。https://engineering.classdojo.com/blog/2015/02/06/rolling-rate-limiter/

*/

type SlidingWindowCounter struct {
	mutex           sync.Mutex
	windowSize      int64
	currentCount    int64
	lastWindowCount int64
	windowStart     time.Time
	interval        time.Duration
}

func NewSlidingWindowCounter(windowSize int64, interval time.Duration) *SlidingWindowCounter {
	if interval <= 0 {
		panic("interval must be > 0")
	}
	if windowSize <= 0 {
		panic("windowSize must be > 0")
	}
	w := &SlidingWindowCounter{
		windowSize:   windowSize,
		currentCount: 0,
		windowStart:  time.Now(),
		interval:     interval,
	}

	return w
}

func (w *SlidingWindowCounter) Allow() bool {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	now := time.Now()
	elapsed := now.Sub(w.windowStart)
	if elapsed >= w.interval {
		windowsPassed := int64(elapsed / w.interval)
		if windowsPassed == 1 {
			w.lastWindowCount = w.currentCount
		} else {
			w.lastWindowCount = 0
		}

		w.windowStart = w.windowStart.Add(time.Duration(windowsPassed) * w.interval)
		w.currentCount = 0
		elapsed = now.Sub(w.windowStart)
	}
	count := float64(w.lastWindowCount)*float64(1-float64(w.lastWindowCount)/float64(w.interval)) + float64(w.currentCount)
	if count < float64(w.windowSize) {
		w.currentCount++
		return true
	}

	return false
}
