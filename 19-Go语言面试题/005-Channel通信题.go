/**
 * Go语言面试题 - Channel通信篇
 * 难度：🟡 进阶级
 * 主题：channel类型、select、pattern实现
 */

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// ================================
// 题目1: Channel基础操作
// ================================

func question1() {
	fmt.Println("=== 题目1: Channel基础 ===")
	
	// 无缓冲channel（同步）
	unbuffered := make(chan int)
	
	go func() {
		fmt.Println("Sending to unbuffered channel...")
		unbuffered <- 42 // 阻塞直到有接收者
		fmt.Println("Sent to unbuffered channel")
	}()
	
	time.Sleep(10 * time.Millisecond)
	fmt.Println("About to receive from unbuffered channel...")
	value := <-unbuffered
	fmt.Printf("Received from unbuffered: %d\n", value)
	
	// 有缓冲channel（异步）
	buffered := make(chan int, 2)
	buffered <- 1 // 不阻塞
	buffered <- 2 // 不阻塞
	// buffered <- 3 // 这会阻塞，因为缓冲区满了
	
	fmt.Printf("Buffered channel values: %d, %d\n", <-buffered, <-buffered)
	
	// 面试问题：
	// 1. 无缓冲channel和有缓冲channel的区别？
	// 2. channel什么时候会阻塞？
	// 3. 如何判断channel是否已关闭？
}

// ================================
// 题目2: Channel关闭和range
// ================================

func question2() {
	fmt.Println("\n=== 题目2: Channel关闭 ===")
	
	ch := make(chan int, 5)
	
	// 生产者goroutine
	go func() {
		defer close(ch) // 生产者负责关闭channel
		for i := 0; i < 5; i++ {
			ch <- i
			fmt.Printf("Sent: %d\n", i)
		}
		fmt.Println("Producer finished")
	}()
	
	// 消费者：方式1 - 使用for-range
	fmt.Println("Consumer using range:")
	for value := range ch {
		fmt.Printf("Received: %d\n", value)
	}
	
	// 新的channel演示第二种方式
	ch2 := make(chan int, 3)
	
	go func() {
		defer close(ch2)
		for i := 10; i < 13; i++ {
			ch2 <- i
		}
	}()
	
	// 消费者：方式2 - 检查channel状态
	fmt.Println("\nConsumer checking channel state:")
	for {
		value, ok := <-ch2
		if !ok {
			fmt.Println("Channel closed")
			break
		}
		fmt.Printf("Received: %d\n", value)
	}
	
	// 面试问题：
	// 1. 重复关闭channel会怎样？
	// 2. 向已关闭的channel发送数据会怎样？
	// 3. 从已关闭的channel接收数据会怎样？
}

// ================================
// 题目3: Select语句
// ================================

func question3() {
	fmt.Println("\n=== 题目3: Select语句 ===")
	
	ch1 := make(chan string)
	ch2 := make(chan string)
	
	// 启动两个goroutine
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "from ch1"
	}()
	
	go func() {
		time.Sleep(50 * time.Millisecond)
		ch2 <- "from ch2"
	}()
	
	// 使用select等待任一channel
	select {
	case msg1 := <-ch1:
		fmt.Printf("Received: %s\n", msg1)
	case msg2 := <-ch2:
		fmt.Printf("Received: %s\n", msg2)
	case <-time.After(200 * time.Millisecond):
		fmt.Println("Timeout")
	}
	
	// Select with default case (非阻塞)
	select {
	case msg := <-ch1:
		fmt.Printf("Got message: %s\n", msg)
	default:
		fmt.Println("No message available")
	}
	
	// 面试问题：
	// 1. select语句的执行顺序是什么？
	// 2. 如果多个case同时满足条件会怎样？
	// 3. 空select{}有什么用？
}

// ================================
// 题目4: Channel方向(单向channel)
// ================================

// 只发送channel
func send(ch chan<- int) {
	for i := 0; i < 3; i++ {
		ch <- i
		fmt.Printf("Sent: %d\n", i)
	}
	close(ch)
}

// 只接收channel
func receive(ch <-chan int) {
	for value := range ch {
		fmt.Printf("Received: %d\n", value)
	}
}

func question4() {
	fmt.Println("\n=== 题目4: 单向Channel ===")
	
	ch := make(chan int)
	
	go send(ch)    // 传递给只发送函数
	receive(ch)    // 传递给只接收函数
	
	fmt.Println("Channel operations completed")
	
	// 面试问题：
	// 1. 单向channel的好处是什么？
	// 2. 双向channel能转换为单向channel吗？
	// 3. 单向channel能转换为双向channel吗？
}

// ================================
// 题目5: Channel模式 - Fan-in/Fan-out
// ================================

// Fan-out: 一个输入分发给多个worker
func fanOut(input <-chan int, workers int) []<-chan int {
	outputs := make([]<-chan int, workers)
	
	for i := 0; i < workers; i++ {
		output := make(chan int)
		outputs[i] = output
		
		go func(out chan int, workerID int) {
			defer close(out)
			for value := range input {
				result := value * value // 模拟处理
				fmt.Printf("Worker %d processed %d -> %d\n", workerID, value, result)
				out <- result
			}
		}(output, i)
	}
	
	return outputs
}

// Fan-in: 多个输入合并到一个输出
func fanIn(inputs ...<-chan int) <-chan int {
	output := make(chan int)
	var wg sync.WaitGroup
	
	// 为每个输入创建一个goroutine
	for i, input := range inputs {
		wg.Add(1)
		go func(ch <-chan int, id int) {
			defer wg.Done()
			for value := range ch {
				fmt.Printf("Fan-in from source %d: %d\n", id, value)
				output <- value
			}
		}(input, i)
	}
	
	// 等待所有输入完成后关闭输出
	go func() {
		wg.Wait()
		close(output)
	}()
	
	return output
}

func question5() {
	fmt.Println("\n=== 题目5: Fan-in/Fan-out模式 ===")
	
	// 创建输入数据
	input := make(chan int)
	go func() {
		defer close(input)
		for i := 1; i <= 6; i++ {
			input <- i
		}
	}()
	
	// Fan-out: 分发给3个worker
	outputs := fanOut(input, 3)
	
	// Fan-in: 合并所有worker的输出
	result := fanIn(outputs...)
	
	// 收集结果
	fmt.Println("Final results:")
	for value := range result {
		fmt.Printf("Result: %d\n", value)
	}
	
	// 面试问题：
	// 1. Fan-in/Fan-out模式的应用场景？
	// 2. 如何处理worker的负载均衡？
	// 3. 这种模式的优缺点是什么？
}

// ================================
// 题目6: Pipeline模式
// ================================

func generator(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for _, num := range nums {
			out <- num
		}
	}()
	return out
}

func square(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for num := range in {
			out <- num * num
		}
	}()
	return out
}

func filter(in <-chan int, predicate func(int) bool) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for num := range in {
			if predicate(num) {
				out <- num
			}
		}
	}()
	return out
}

func question6() {
	fmt.Println("\n=== 题目6: Pipeline模式 ===")
	
	// 构建pipeline: generator -> square -> filter
	numbers := generator(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	squared := square(numbers)
	evenSquares := filter(squared, func(n int) bool {
		return n%2 == 0
	})
	
	// 处理结果
	fmt.Println("Even squares:")
	for result := range evenSquares {
		fmt.Printf("Result: %d\n", result)
	}
	
	// 面试问题：
	// 1. Pipeline模式的优势是什么？
	// 2. 如何处理pipeline中的错误？
	// 3. 如何实现pipeline的取消机制？
}

// ================================
// 题目7: Worker Pool模式
// ================================

type Job struct {
	ID   int
	Data int
}

type Result struct {
	JobID  int
	Result int
	Worker int
}

func worker(id int, jobs <-chan Job, results chan<- Result) {
	for job := range jobs {
		// 模拟工作
		time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)
		result := job.Data * 2
		
		results <- Result{
			JobID:  job.ID,
			Result: result,
			Worker: id,
		}
	}
}

func question7() {
	fmt.Println("\n=== 题目7: Worker Pool模式 ===")
	
	const numWorkers = 3
	const numJobs = 9
	
	jobs := make(chan Job, numJobs)
	results := make(chan Result, numJobs)
	
	// 启动workers
	for i := 1; i <= numWorkers; i++ {
		go worker(i, jobs, results)
	}
	
	// 发送jobs
	for j := 1; j <= numJobs; j++ {
		jobs <- Job{ID: j, Data: j * 10}
	}
	close(jobs)
	
	// 收集results
	for r := 1; r <= numJobs; r++ {
		result := <-results
		fmt.Printf("Job %d processed by worker %d, result: %d\n",
			result.JobID, result.Worker, result.Result)
	}
	
	// 面试问题：
	// 1. Worker Pool的适用场景？
	// 2. 如何动态调整worker数量？
	// 3. 如何优雅地关闭worker pool？
}

// ================================
// 题目8: Context和Channel
// ================================

func question8() {
	fmt.Println("\n=== 题目8: 超时和取消 ===")
	
	// 使用time.After实现超时
	ch := make(chan string, 1)
	
	go func() {
		time.Sleep(200 * time.Millisecond)
		ch <- "data"
	}()
	
	select {
	case data := <-ch:
		fmt.Printf("Received data: %s\n", data)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("Timeout!")
	}
	
	// 使用done channel实现取消
	done := make(chan struct{})
	result := make(chan int)
	
	go func() {
		for i := 0; i < 1000; i++ {
			select {
			case <-done:
				fmt.Println("Work cancelled")
				return
			default:
				// 模拟工作
				time.Sleep(1 * time.Millisecond)
			}
		}
		result <- 42
	}()
	
	// 50ms后取消工作
	time.AfterFunc(50*time.Millisecond, func() {
		close(done)
	})
	
	select {
	case res := <-result:
		fmt.Printf("Work completed: %d\n", res)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("Work was cancelled or timed out")
	}
	
	// 面试问题：
	// 1. Channel和Context的区别？
	// 2. 如何实现可取消的操作？
	// 3. time.After的内存泄漏问题？
}

// ================================
// 题目9: Channel的内存模型
// ================================

func question9() {
	fmt.Println("\n=== 题目9: Channel内存模型 ===")
	
	var a int
	ch := make(chan struct{})
	
	go func() {
		a = 1           // happens before
		ch <- struct{}{}  // send
	}()
	
	<-ch  // receive
	fmt.Printf("a = %d\n", a) // 保证能读到 a = 1
	
	// 缓冲channel的例子
	buffered := make(chan int, 1)
	var b int
	
	go func() {
		b = 2
		buffered <- 1
	}()
	
	<-buffered
	fmt.Printf("b = %d\n", b) // 保证能读到 b = 2
	
	// 面试问题：
	// 1. Go的内存模型中channel的保证是什么？
	// 2. happens-before关系是什么？
	// 3. 为什么channel操作能保证内存可见性？
}

func main() {
	rand.Seed(time.Now().UnixNano())
	
	question1()
	question2()
	question3()
	question4()
	question5()
	question6()
	question7()
	question8()
	question9()
}
