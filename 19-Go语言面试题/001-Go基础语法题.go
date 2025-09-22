/**
 * Go语言面试题 - 基础语法篇
 * 难度：🟢 入门级
 * 主题：变量声明、类型转换、常量定义
 */

package main

import (
	"fmt"
	"unsafe"
)

// ================================
// 题目1: 变量声明的几种方式
// ================================

func question1() {
	fmt.Println("=== 题目1: 变量声明方式 ===")
	
	// 问题：以下哪些变量声明方式是正确的？说出它们的区别
	
	// 方式1: var声明
	var a int
	var b int = 10
	var c = 20
	
	// 方式2: 短变量声明
	d := 30
	
	// 方式3: 多变量声明
	var (
		e int
		f string = "hello"
		g        = true
	)
	
	// 方式4: 多重赋值
	h, i := 40, "world"
	
	fmt.Printf("a=%d, b=%d, c=%d, d=%d\n", a, b, c, d)
	fmt.Printf("e=%d, f=%s, g=%t\n", e, f, g)
	fmt.Printf("h=%d, i=%s\n", h, i)
	
	// 面试问题：
	// 1. var a int 和 a := 0 有什么区别？
	// 2. 短变量声明(:=)能在函数外使用吗？
	// 3. 零值的概念是什么？
}

// ================================
// 题目2: 类型转换陷阱
// ================================

func question2() {
	fmt.Println("\n=== 题目2: 类型转换 ===")
	
	// 问题：以下代码输出什么？为什么？
	var a int32 = 1
	var b int64 = 2
	
	// 这行代码会编译错误吗？
	// var c = a + b  // 编译错误：cannot use a + b (value of type int32) as int64 value
	
	// 正确的写法
	var c = int64(a) + b
	fmt.Printf("c = %d\n", c)
	
	// 浮点数转整数的陷阱
	f := 3.14159
	i := int(f)
	fmt.Printf("f=%f, i=%d\n", f, i) // 截断，不是四舍五入
	
	// 字符串和数字转换
	s := "123"
	// n := int(s)  // 编译错误：cannot convert s (variable of type string) to type int
	// 正确方法需要使用strconv包
	
	// 面试问题：
	// 1. Go语言的类型转换是显式的还是隐式的？
	// 2. interface{}转具体类型需要注意什么？
	// 3. 类型断言失败会发生什么？
}

// ================================
// 题目3: 常量的特殊性
// ================================

func question3() {
	fmt.Println("\n=== 题目3: 常量特性 ===")
	
	// 问题：以下代码能编译通过吗？
	const (
		a = iota    // 0
		b           // 1  
		c           // 2
		d = "hello"
		e           // "hello"
		f = iota    // 5
		g           // 6
	)
	
	fmt.Printf("a=%d, b=%d, c=%d\n", a, b, c)
	fmt.Printf("d=%s, e=%s\n", d, e)
	fmt.Printf("f=%d, g=%d\n", f, g)
	
	// 类型化常量 vs 无类型常量
	const typedConst int = 42
	const untypedConst = 42
	
	var i8 int8 = untypedConst  // OK，无类型常量可以赋值给兼容类型
	// var i8_2 int8 = typedConst  // 编译错误：类型化常量不能隐式转换
	var i8_2 int8 = int8(typedConst) // OK，显式转换
	
	fmt.Printf("i8=%d, i8_2=%d\n", i8, i8_2)
	
	// 面试问题：
	// 1. iota的工作原理是什么？
	// 2. 常量表达式在编译期计算有什么好处？
	// 3. 为什么Go不允许函数返回值作为常量？
}

// ================================
// 题目4: 作用域陷阱
// ================================

func question4() {
	fmt.Println("\n=== 题目4: 作用域陷阱 ===")
	
	// 经典面试题：这段代码输出什么？
	var x = 10
	fmt.Printf("外部 x = %d\n", x)
	
	if true {
		x := 20  // 这里声明了新变量，遮蔽了外部的x
		fmt.Printf("内部 x = %d\n", x)
	}
	fmt.Printf("外部 x = %d\n", x) // 外部x没有被修改
	
	// 另一个陷阱：循环变量
	var funcs []func()
	for i := 0; i < 3; i++ {
		// 错误的闭包用法
		funcs = append(funcs, func() {
			fmt.Printf("错误: i = %d\n", i) // 都会输出 i = 3
		})
	}
	
	// 正确的写法
	var correctFuncs []func()
	for i := 0; i < 3; i++ {
		i := i // 重新声明，创建新的变量
		correctFuncs = append(correctFuncs, func() {
			fmt.Printf("正确: i = %d\n", i)
		})
	}
	
	fmt.Println("执行错误的闭包:")
	for _, f := range funcs {
		f()
	}
	
	fmt.Println("执行正确的闭包:")
	for _, f := range correctFuncs {
		f()
	}
}

// ================================
// 题目5: 结构体和嵌入
// ================================

type Person struct {
	Name string
	Age  int
}

type Student struct {
	Person    // 嵌入
	StudentID string
}

func question5() {
	fmt.Println("\n=== 题目5: 结构体嵌入 ===")
	
	// 结构体嵌入的使用
	s := Student{
		Person:    Person{Name: "Alice", Age: 20},
		StudentID: "S001",
	}
	
	// 字段提升：可以直接访问嵌入类型的字段
	fmt.Printf("Name: %s, Age: %d, ID: %s\n", s.Name, s.Age, s.StudentID)
	
	// 也可以显式访问
	fmt.Printf("Person Name: %s\n", s.Person.Name)
	
	// 结构体比较
	p1 := Person{Name: "Bob", Age: 25}
	p2 := Person{Name: "Bob", Age: 25}
	fmt.Printf("p1 == p2: %t\n", p1 == p2) // true，所有字段都相等
	
	// 面试问题：
	// 1. 什么情况下结构体不能比较？
	// 2. 嵌入和组合的区别是什么？
	// 3. 如何实现结构体的深拷贝？
}

// ================================
// 题目6: 空接口和反射基础
// ================================

func question6() {
	fmt.Println("\n=== 题目6: 空接口 ===")
	
	// 空接口可以持有任何值
	var i interface{}
	
	i = 42
	fmt.Printf("i = %v, type = %T\n", i, i)
	
	i = "hello"
	fmt.Printf("i = %v, type = %T\n", i, i)
	
	i = []int{1, 2, 3}
	fmt.Printf("i = %v, type = %T\n", i, i)
	
	// 类型断言
	if s, ok := i.(string); ok {
		fmt.Printf("i is string: %s\n", s)
	} else {
		fmt.Println("i is not string")
	}
	
	// switch类型断言
	switch v := i.(type) {
	case int:
		fmt.Printf("Integer: %d\n", v)
	case string:
		fmt.Printf("String: %s\n", v)
	case []int:
		fmt.Printf("Integer slice: %v\n", v)
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}
	
	// 面试问题：
	// 1. interface{}的内部结构是什么？
	// 2. 类型断言的性能开销如何？
	// 3. nil接口和接口nil的区别？
}

// ================================
// 题目7: 值类型vs引用类型
// ================================

func modifyArray(arr [3]int) {
	arr[0] = 100
}

func modifySlice(slice []int) {
	slice[0] = 100
}

func modifySliceAppend(slice []int) []int {
	return append(slice, 4)
}

func question7() {
	fmt.Println("\n=== 题目7: 值类型vs引用类型 ===")
	
	// 数组是值类型
	arr := [3]int{1, 2, 3}
	fmt.Printf("原始数组: %v\n", arr)
	modifyArray(arr)
	fmt.Printf("修改后数组: %v\n", arr) // 没有变化
	
	// 切片是引用类型
	slice := []int{1, 2, 3}
	fmt.Printf("原始切片: %v\n", slice)
	modifySlice(slice)
	fmt.Printf("修改后切片: %v\n", slice) // 元素被修改
	
	// 但是append可能会改变底层数组
	slice2 := []int{1, 2, 3}
	newSlice := modifySliceAppend(slice2)
	fmt.Printf("原切片: %v, 新切片: %v\n", slice2, newSlice)
	
	// 查看切片的容量
	fmt.Printf("slice2 len=%d, cap=%d\n", len(slice2), cap(slice2))
	fmt.Printf("newSlice len=%d, cap=%d\n", len(newSlice), cap(newSlice))
	
	// 面试问题：
	// 1. make和new的区别是什么？
	// 2. 切片扩容的策略是什么？
	// 3. map是线程安全的吗？
}

// ================================
// 题目8: 内存对齐
// ================================

type ExampleStruct struct {
	a bool   // 1 byte
	b int64  // 8 bytes
	c int32  // 4 bytes
}

type OptimizedStruct struct {
	b int64  // 8 bytes
	c int32  // 4 bytes  
	a bool   // 1 byte
}

func question8() {
	fmt.Println("\n=== 题目8: 内存对齐 ===")
	
	fmt.Printf("ExampleStruct size: %d\n", unsafe.Sizeof(ExampleStruct{}))
	fmt.Printf("OptimizedStruct size: %d\n", unsafe.Sizeof(OptimizedStruct{}))
	
	// 查看字段偏移量
	fmt.Printf("ExampleStruct.a offset: %d\n", unsafe.Offsetof(ExampleStruct{}.a))
	fmt.Printf("ExampleStruct.b offset: %d\n", unsafe.Offsetof(ExampleStruct{}.b))
	fmt.Printf("ExampleStruct.c offset: %d\n", unsafe.Offsetof(ExampleStruct{}.c))
	
	// 面试问题：
	// 1. 为什么需要内存对齐？
	// 2. 如何优化结构体的内存布局？
	// 3. 空结构体struct{}的大小是多少？
}

func main() {
	question1()
	question2()
	question3() 
	question4()
	question5()
	question6()
	question7()
	question8()
}
