package main

import (
	"fmt"
	"sync"
)

/*
*
打印1-1000的数组，由100个协程打印，1号打印1结尾的数字，2号打印2结尾的，以此类推。
*/
func PrintOneToThousand() {
	chanMap := make(map[int]chan int)
	s := make(chan struct{})
	for i := 1; i <= 100; i++ {
		ch := make(chan int)
		chanMap[i] = ch
		go func(ch chan int) {
			for {
				select {
				case n := <-ch:
					fmt.Printf("%d号协程打印:%4d\n", i, n)
					s <- struct{}{}
				}
			}

		}(ch)
	}

	for i := 1; i <= 1000; i++ {
		n := i % 100
		if n == 0 {
			n = 100
		}
		ch := chanMap[n]
		ch <- i
		<-s
	}

	// time.Sleep(2 * time.Second)
}

// 三个协程交替打印abc10次
func PrintABC10Times() {
	ch1 := make(chan struct{})
	ch2 := make(chan struct{})
	ch3 := make(chan struct{})

	wg := sync.WaitGroup{}
	wg.Add(3)
	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i++ {
			<-ch1
			fmt.Print("a")
			ch2 <- struct{}{}
		}
		// 避免第三个协程卡住不能退出导致死锁
		<-ch1
	}()

	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i++ {
			<-ch2
			fmt.Print("b")
			ch3 <- struct{}{}
		}
	}()
	go func() {
		defer wg.Done()
		for i := 1; i <= 10; i++ {
			<-ch3
			fmt.Print("c")
			ch1 <- struct{}{}
		}
	}()
	ch1 <- struct{}{}
	wg.Wait()

}

func main() {
	PrintABC10Times()
}
