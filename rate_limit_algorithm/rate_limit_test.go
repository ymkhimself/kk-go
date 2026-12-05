package rate_limit_algorithm

import (
	"fmt"
	"testing"
	"time"
)

func TestTokenBucketLimiter(t *testing.T) {
	tl := TokenBucketLimiter{}
	tl.Init(50.0, 10.0) // 容量10个，1秒补充5个
	for i := 0; i < 20; i++ {
		if tl.Allow() {
			fmt.Println("第", i, "次通过")
		} else {
			fmt.Println("第", i, "次没通过")
		}
	}
	time.Sleep(1 * time.Second)
	for i := 20; i < 30; i++ {
		if tl.Allow() {
			fmt.Println("第", i, "次通过")
		} else {
			fmt.Println("第", i, "次没通过")
		}
	}

}

func TestLimiter(t *testing.T) {
	//limiter := rate.NewLimiter(rate.Limit(5), 20)
}
