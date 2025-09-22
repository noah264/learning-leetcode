/**
 * Go语言面试题 - 内存逃逸分析篇
 * 难度：🔴 高级
 * 主题：内存逃逸、栈vs堆、性能优化
 * 
 * 运行命令: go run -gcflags="-m" 011-内存逃逸题.go
 * 分析逃逸: go build -gcflags="-m -l" 011-内存逃逸题.go
 */

package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

// ================================
// 题目1: 基础逃逸场景
// ================================

// 返回局部变量指针 - 必定逃逸
func returnPointer() *int {
	x := 42 // x会逃逸到堆上
	return &x
}

// 返回局部变量值 - 不逃逸
func returnValue() int {
	x := 42 // x在栈上
	return x
}

// 大对象 - 可能逃逸
func largeObject() {
	// 大数组可能逃逸到堆上
	large := make([]int, 10000)
	_ = large[0]
}

func question1() {
	fmt.Println("=== 题目1: 基础逃逸场景 ===")
	
	// 获取堆分配统计
	var m1, m2 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m1)
	
	// 调用函数
	ptr := returnPointer() // 会在堆上分配
	val := returnValue()   // 不会在堆上分配
	largeObject()          // 可能在堆上分配
	
	runtime.GC()
	runtime.ReadMemStats(&m2)
	
	fmt.Printf("返回指针: %d\n", *ptr)
	fmt.Printf("返回值: %d\n", val)
	fmt.Printf("堆分配次数: %d\n", m2.Mallocs-m1.Mallocs)
	
	// 面试问题：
	// 1. 什么情况下变量会逃逸到堆上？
	// 2. 如何分析逃逸情况？
	// 3. 逃逸对性能有什么影响？
}

// ================================
// 题目2: 接口逃逸
// ================================

func processValue(i interface{}) {
	fmt.Printf("Processing: %v\n", i)
}

func processIntPointer(i *int) {
	fmt.Printf("Processing pointer: %d\n", *i)
}

func question2() {
	fmt.Println("\n=== 题目2: 接口逃逸 ===")
	
	x := 100
	
	// 传递给interface{}会导致逃逸
	processValue(x) // x会被装箱，逃逸到堆上
	
	// 传递指针不一定逃逸
	processIntPointer(&x) // 取决于函数实现
	
	// 类型断言
	var i interface{} = 42
	if v, ok := i.(int); ok {
		fmt.Printf("Type assertion result: %d\n", v)
	}
	
	// 面试问题：
	// 1. 为什么interface{}会导致逃逸？
	// 2. 如何避免interface{}导致的逃逸？
	// 3. 空接口的内部结构是什么？
}

// ================================
// 题目3: 切片逃逸
// ================================

func makeSliceOnStack() {
	// 小切片，容量已知，可能在栈上分配
	s := make([]int, 10)
	s[0] = 1
	_ = s
}

func makeSliceOnHeap() []int {
	// 返回切片会逃逸
	s := make([]int, 10)
	s[0] = 1
	return s // s逃逸到堆上
}

func appendSlice() {
	s := make([]int, 0, 5)
	for i := 0; i < 10; i++ {
		s = append(s, i) // 扩容时会逃逸
	}
	_ = s
}

func question3() {
	fmt.Println("\n=== 题目3: 切片逃逸 ===")
	
	var m1, m2 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m1)
	
	makeSliceOnStack()
	heapSlice := makeSliceOnHeap()
	appendSlice()
	
	runtime.ReadMemStats(&m2)
	
	fmt.Printf("堆切片第一个元素: %d\n", heapSlice[0])
	fmt.Printf("堆分配次数: %d\n", m2.Mallocs-m1.Mallocs)
	
	// 面试问题：
	// 1. 什么时候切片会逃逸？
	// 2. append操作何时会导致逃逸？
	// 3. 如何预分配切片避免逃逸？
}

// ================================
// 题目4: 闭包逃逸
// ================================

func createClosure() func() int {
	x := 10
	// 闭包捕获了x，x会逃逸
	return func() int {
		x++
		return x
	}
}

func noEscapeClosure() {
	x := 10
	f := func() {
		fmt.Printf("Local closure: %d\n", x)
	}
	f() // 局部调用，x不逃逸
}

func question4() {
	fmt.Println("\n=== 题目4: 闭包逃逸 ===")
	
	// 返回闭包会导致变量逃逸
	closure := createClosure()
	fmt.Printf("Closure result: %d\n", closure())
	fmt.Printf("Closure result: %d\n", closure())
	
	// 局部闭包不会逃逸
	noEscapeClosure()
	
	// 面试问题：
	// 1. 闭包什么时候会导致变量逃逸？
	// 2. 如何避免闭包导致的逃逸？
	// 3. 闭包的内存模型是什么？
}

// ================================
// 题目5: 协程逃逸
// ================================

func goroutineEscape() {
	x := 42
	
	// goroutine引用了局部变量，导致逃逸
	go func() {
		fmt.Printf("Goroutine value: %d\n", x)
	}()
}

func noGoroutineEscape() {
	x := 42
	
	// 传值给goroutine，不会逃逸
	go func(val int) {
		fmt.Printf("Goroutine param: %d\n", val)
	}(x)
}

func question5() {
	fmt.Println("\n=== 题目5: 协程逃逸 ===")
	
	goroutineEscape()    // x会逃逸
	noGoroutineEscape()  // x不会逃逸
	
	runtime.Gosched() // 让goroutine运行
	
	// 面试问题：
	// 1. goroutine什么时候会导致变量逃逸？
	// 2. 如何避免goroutine导致的逃逸？
	// 3. 协程栈是如何管理的？
}

// ================================
// 题目6: 动态类型逃逸
// ================================

type Shape interface {
	Area() float64
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return 3.14 * c.Radius * c.Radius
}

func processShape(s Shape) {
	fmt.Printf("Area: %.2f\n", s.Area())
}

func createCircle() Shape {
	// 返回接口会导致逃逸
	c := Circle{Radius: 5}
	return c // c逃逸到堆上
}

func question6() {
	fmt.Println("\n=== 题目6: 动态类型逃逸 ===")
	
	// 直接创建并传递
	c1 := Circle{Radius: 3}
	processShape(c1) // c1可能逃逸
	
	// 通过函数返回
	s := createCircle() // 逃逸
	processShape(s)
	
	// 面试问题：
	// 1. 接口类型何时会导致逃逸？
	// 2. 值接收者和指针接收者对逃逸的影响？
	// 3. 如何优化接口相关的逃逸？
}

// ================================
// 题目7: 逃逸分析实例
// ================================

func benchmark() {
	const iterations = 1000000
	
	// 测试栈分配性能
	start := runtime.Nanotime()
	for i := 0; i < iterations; i++ {
		x := 42
		_ = x
	}
	stackTime := runtime.Nanotime() - start
	
	// 测试堆分配性能
	start = runtime.Nanotime()
	for i := 0; i < iterations; i++ {
		x := new(int)
		*x = 42
		_ = x
	}
	heapTime := runtime.Nanotime() - start
	
	fmt.Printf("栈分配时间: %d ns\n", stackTime/iterations)
	fmt.Printf("堆分配时间: %d ns\n", heapTime/iterations)
	fmt.Printf("堆分配比栈分配慢: %.2fx\n", float64(heapTime)/float64(stackTime))
}

func question7() {
	fmt.Println("\n=== 题目7: 性能对比 ===")
	
	// 获取内存统计
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	
	fmt.Printf("当前堆大小: %d KB\n", m.Alloc/1024)
	fmt.Printf("总分配次数: %d\n", m.Mallocs)
	
	benchmark()
	
	// 面试问题：
	// 1. 栈分配和堆分配的性能差异有多大？
	// 2. 如何在代码中避免不必要的逃逸？
	// 3. 逃逸分析的局限性是什么？
}

// ================================
// 题目8: 优化建议
// ================================

// 不好的写法：频繁的interface{}装箱
func badPrintf(items []interface{}) {
	for _, item := range items {
		fmt.Printf("%v ", item) // 每个item都会逃逸
	}
	fmt.Println()
}

// 好的写法：类型断言或泛型
func goodPrintInts(items []int) {
	for _, item := range items {
		fmt.Printf("%d ", item) // 不会逃逸
	}
	fmt.Println()
}

// 避免返回指针
func badCreateStruct() *Circle {
	c := Circle{Radius: 1} // 逃逸
	return &c
}

func goodCreateStruct() Circle {
	c := Circle{Radius: 1} // 不逃逸
	return c
}

// 预分配切片
func badAppend() []int {
	var s []int
	for i := 0; i < 1000; i++ {
		s = append(s, i) // 多次扩容和逃逸
	}
	return s
}

func goodPrealloc() []int {
	s := make([]int, 0, 1000) // 预分配容量
	for i := 0; i < 1000; i++ {
		s = append(s, i) // 避免扩容
	}
	return s
}

func question8() {
	fmt.Println("\n=== 题目8: 优化建议 ===")
	
	// 测试interface{}的影响
	interfaces := []interface{}{1, 2, 3, 4, 5}
	badPrintf(interfaces)
	
	ints := []int{1, 2, 3, 4, 5}
	goodPrintInts(ints)
	
	// 测试结构体创建
	ptrCircle := badCreateStruct()
	valCircle := goodCreateStruct()
	
	fmt.Printf("指针圆面积: %.2f\n", ptrCircle.Area())
	fmt.Printf("值圆面积: %.2f\n", valCircle.Area())
	
	// 测试预分配
	_ = badAppend()
	_ = goodPrealloc()
	
	// 面试问题：
	// 1. 如何减少interface{}导致的逃逸？
	// 2. 什么时候应该返回指针？
	// 3. 预分配对性能有什么帮助？
}

// ================================
// 题目9: 内存对齐对逃逸的影响
// ================================

type BadStruct struct {
	a bool  // 1 byte
	b int64 // 8 bytes
	c bool  // 1 byte
	d int64 // 8 bytes
}

type GoodStruct struct {
	b int64 // 8 bytes
	d int64 // 8 bytes
	a bool  // 1 byte
	c bool  // 1 byte
}

func question9() {
	fmt.Println("\n=== 题目9: 内存对齐影响 ===")
	
	fmt.Printf("BadStruct size: %d bytes\n", unsafe.Sizeof(BadStruct{}))
	fmt.Printf("GoodStruct size: %d bytes\n", unsafe.Sizeof(GoodStruct{}))
	
	// 大小不同可能影响逃逸决策
	bad := BadStruct{a: true, b: 100, c: false, d: 200}
	good := GoodStruct{a: true, b: 100, c: false, d: 200}
	
	fmt.Printf("Bad struct: %+v\n", bad)
	fmt.Printf("Good struct: %+v\n", good)
	
	// 面试问题：
	// 1. 内存对齐如何影响逃逸决策？
	// 2. 结构体字段顺序对性能有什么影响？
	// 3. 如何分析结构体的内存布局？
}

func main() {
	fmt.Println("内存逃逸分析示例")
	fmt.Println("运行 go run -gcflags=\"-m\" 查看逃逸分析")
	fmt.Println()
	
	question1()
	question2()
	question3()
	question4()
	question5()
	question6()
	question7()
	question8()
	question9()
	
	// 强制GC查看内存情况
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("\n最终堆大小: %d KB\n", m.Alloc/1024)
}
