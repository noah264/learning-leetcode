/**
 * Go语言面试题 - Goroutine并发篇
 * 难度：🟡 进阶级
 * 主题：goroutine创建、生命周期、调度器
 */

package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// ================================
// 题目1: Goroutine基础使用
// ================================

func question1() {
	fmt.Println("=== 题目1: Goroutine基础 ===")
	
	// 经典面试题：这段代码输出什么？
	for i := 0; i < 5; i++ {
		go func() {
			fmt.Printf("goroutine: %d\n", i) // 可能都输出5
		}()
	}
	
	// 正确的写法1：传递参数
	for i := 0; i < 5; i++ {
		go func(n int) {
			fmt.Printf("正确方式1: %d\n", n)
		}(i)
	}
	
	// 正确的写法2：在循环内重新声明
	for i := 0; i < 5; i++ {
		i := i // 重新声明
		go func() {
			fmt.Printf("正确方式2: %d\n", i)
		}()
	}
	
	time.Sleep(100 * time.Millisecond) // 等待goroutine完成
	
	// 面试问题：
	// 1. goroutine的栈大小是多少？如何增长？
	// 2. 如何控制goroutine的数量？
	// 3. main goroutine结束后会发生什么？
}

// ================================
// 题目2: Goroutine泄露检测
// ================================

func leakyFunction() {
	ch := make(chan int)
	
	go func() {
		// 这个goroutine会永远阻塞，造成泄露
		val := <-ch // 永远不会收到数据
		fmt.Println("received:", val)
	}()
	
	// 函数返回，但goroutine还在运行
}

func question2() {
	fmt.Println("\n=== 题目2: Goroutine泄露 ===")
	
	fmt.Printf("Goroutines before: %d\n", runtime.NumGoroutine())
	
	// 创建泄露的goroutine
	for i := 0; i < 3; i++ {
		leakyFunction()
	}
	
	time.Sleep(10 * time.Millisecond)
	fmt.Printf("Goroutines after: %d\n", runtime.NumGoroutine())
	
	// 正确的做法：使用context或者closed channel来通知退出
	fixedFunction()
	
	// 面试问题：
	// 1. 如何检测goroutine泄露？
	// 2. 什么情况下会发生goroutine泄露？
	// 3. 如何避免goroutine泄露？
}

func fixedFunction() {
	ch := make(chan int)
	done := make(chan struct{})
	
	go func() {
		select {
		case val := <-ch:
			fmt.Println("received:", val)
		case <-done:
			fmt.Println("goroutine exit")
			return
		}
	}()
	
	// 通知goroutine退出
	close(done)
	time.Sleep(10 * time.Millisecond)
}

// ================================
// 题目3: WaitGroup使用
// ================================

func question3() {
	fmt.Println("\n=== 题目3: WaitGroup使用 ===")
	
	var wg sync.WaitGroup
	
	// 启动多个goroutine
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			fmt.Printf("Worker %d starting\n", n)
			time.Sleep(time.Duration(n) * 10 * time.Millisecond)
			fmt.Printf("Worker %d finished\n", n)
		}(i)
	}
	
	fmt.Println("Waiting for workers...")
	wg.Wait()
	fmt.Println("All workers finished")
	
	// 常见错误示例
	demonstrateWaitGroupMistakes()
	
	// 面试问题：
	// 1. WaitGroup的Add()可以在goroutine内部调用吗？
	// 2. WaitGroup可以重复使用吗？
	// 3. 如果Add()的参数是负数会怎样？
}

func demonstrateWaitGroupMistakes() {
	fmt.Println("\n--- WaitGroup常见错误 ---")
	
	var wg sync.WaitGroup
	
	// 错误1：在goroutine里调用Add
	// for i := 0; i < 3; i++ {
	// 	go func(n int) {
	// 		wg.Add(1)  // 可能导致race condition
	// 		defer wg.Done()
	// 		fmt.Printf("Task %d\n", n)
	// 	}(i)
	// }
	
	// 正确做法：在goroutine外部调用Add
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			fmt.Printf("Correct task %d\n", n)
		}(i)
	}
	
	wg.Wait()
}

// ================================
// 题目4: Goroutine调度器
// ================================

func question4() {
	fmt.Println("\n=== 题目4: Goroutine调度 ===")
	
	// 展示调度器行为
	fmt.Printf("GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))
	fmt.Printf("NumCPU: %d\n", runtime.NumCPU())
	
	// CPU密集型任务
	var wg sync.WaitGroup
	start := time.Now()
	
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			count := 0
			for j := 0; j < 1000000; j++ {
				count++
			}
			fmt.Printf("CPU task %d finished, count: %d\n", n, count)
		}(i)
	}
	
	wg.Wait()
	fmt.Printf("CPU tasks completed in: %v\n", time.Since(start))
	
	// 展示Gosched的使用
	demonstrateGosched()
	
	// 面试问题：
	// 1. GMP模型是什么？
	// 2. 什么时候goroutine会被调度？
	// 3. runtime.Gosched()的作用是什么？
}

func demonstrateGosched() {
	fmt.Println("\n--- runtime.Gosched() 示例 ---")
	
	go func() {
		for i := 0; i < 3; i++ {
			fmt.Printf("goroutine 1: %d\n", i)
			runtime.Gosched() // 主动让出CPU
		}
	}()
	
	go func() {
		for i := 0; i < 3; i++ {
			fmt.Printf("goroutine 2: %d\n", i)
			runtime.Gosched() // 主动让出CPU
		}
	}()
	
	time.Sleep(10 * time.Millisecond)
}

// ================================
// 题目5: Goroutine vs OS线程
// ================================

func question5() {
	fmt.Println("\n=== 题目5: Goroutine vs 线程 ===")
	
	// 展示goroutine的轻量性
	const numGoroutines = 10000
	
	var wg sync.WaitGroup
	start := time.Now()
	
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			// 模拟一些工作
			time.Sleep(1 * time.Microsecond)
		}(i)
	}
	
	wg.Wait()
	duration := time.Since(start)
	
	fmt.Printf("Created and executed %d goroutines in: %v\n", numGoroutines, duration)
	fmt.Printf("Average time per goroutine: %v\n", duration/numGoroutines)
	
	// 面试问题：
	// 1. goroutine和OS线程的区别是什么？
	// 2. 一个OS线程可以运行多少个goroutine？
	// 3. goroutine的栈是怎么管理的？
}

// ================================
// 题目6: Goroutine panic处理
// ================================

func question6() {
	fmt.Println("\n=== 题目6: Panic处理 ===")
	
	var wg sync.WaitGroup
	
	// 启动多个goroutine，其中一个会panic
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					fmt.Printf("Goroutine %d recovered from panic: %v\n", n, r)
				}
			}()
			
			if n == 1 {
				panic(fmt.Sprintf("Panic in goroutine %d", n))
			}
			
			fmt.Printf("Goroutine %d completed normally\n", n)
		}(i)
	}
	
	wg.Wait()
	fmt.Println("All goroutines finished")
	
	// 面试问题：
	// 1. goroutine中的panic会影响其他goroutine吗？
	// 2. 如何优雅地处理goroutine中的panic？
	// 3. main goroutine panic会怎样？
}

// ================================
// 题目7: Goroutine池
// ================================

type Pool struct {
	work chan func()
	wg   sync.WaitGroup
}

func NewPool(workers int) *Pool {
	p := &Pool{
		work: make(chan func()),
	}
	
	// 启动worker goroutines
	for i := 0; i < workers; i++ {
		go func() {
			for job := range p.work {
				job()
				p.wg.Done()
			}
		}()
	}
	
	return p
}

func (p *Pool) Submit(job func()) {
	p.wg.Add(1)
	p.work <- job
}

func (p *Pool) Wait() {
	p.wg.Wait()
}

func (p *Pool) Close() {
	close(p.work)
}

func question7() {
	fmt.Println("\n=== 题目7: Goroutine池 ===")
	
	// 创建一个有3个worker的goroutine池
	pool := NewPool(3)
	
	// 提交10个任务
	for i := 0; i < 10; i++ {
		taskID := i
		pool.Submit(func() {
			fmt.Printf("Processing task %d by worker\n", taskID)
			time.Sleep(10 * time.Millisecond)
		})
	}
	
	// 等待所有任务完成
	pool.Wait()
	pool.Close()
	
	fmt.Println("All tasks completed")
	
	// 面试问题：
	// 1. 为什么需要goroutine池？
	// 2. 如何控制goroutine池的大小？
	// 3. goroutine池的优缺点是什么？
}

func main() {
	question1()
	question2()
	question3()
	question4()
	question5()
	question6()
	question7()
	
	// 等待所有goroutine完成
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("\nFinal goroutine count: %d\n", runtime.NumGoroutine())
}
