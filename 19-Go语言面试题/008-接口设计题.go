/**
 * Go语言面试题 - 接口设计篇
 * 难度：🟡 进阶级
 * 主题：interface设计、类型断言、空接口、接口组合
 */

package main

import (
	"fmt"
	"io"
	"reflect"
	"strings"
)

// ================================
// 题目1: 接口定义和实现
// ================================

// 定义接口
type Animal interface {
	Speak() string
	Move() string
}

// 实现接口的结构体
type Dog struct {
	Name string
}

func (d Dog) Speak() string {
	return "Woof! My name is " + d.Name
}

func (d Dog) Move() string {
	return "Running on four legs"
}

type Bird struct {
	Species string
}

func (b Bird) Speak() string {
	return "Tweet! I'm a " + b.Species
}

func (b Bird) Move() string {
	return "Flying with wings"
}

func question1() {
	fmt.Println("=== 题目1: 接口实现 ===")
	
	// 接口类型可以持有实现了该接口的任何类型
	var animal Animal
	
	animal = Dog{Name: "Buddy"}
	fmt.Printf("Dog: %s, %s\n", animal.Speak(), animal.Move())
	
	animal = Bird{Species: "sparrow"}
	fmt.Printf("Bird: %s, %s\n", animal.Speak(), animal.Move())
	
	// 接口切片
	animals := []Animal{
		Dog{Name: "Max"},
		Bird{Species: "eagle"},
		Dog{Name: "Charlie"},
	}
	
	for i, a := range animals {
		fmt.Printf("Animal %d: %s\n", i+1, a.Speak())
	}
	
	// 面试问题：
	// 1. 接口的隐式实现有什么好处？
	// 2. 空接口interface{}和具体接口有什么区别？
	// 3. 如何判断一个类型是否实现了某个接口？
}

// ================================
// 题目2: 类型断言和类型转换
// ================================

func question2() {
	fmt.Println("\n=== 题目2: 类型断言 ===")
	
	var i interface{} = 42
	
	// 类型断言 - 单返回值（panic风险）
	// value := i.(string) // 这会panic
	
	// 类型断言 - 双返回值（安全）
	if str, ok := i.(string); ok {
		fmt.Printf("String value: %s\n", str)
	} else {
		fmt.Println("i is not a string")
	}
	
	if num, ok := i.(int); ok {
		fmt.Printf("Integer value: %d\n", num)
	}
	
	// switch类型断言
	var animals []interface{} = []interface{}{
		Dog{Name: "Buddy"},
		Bird{Species: "parrot"},
		"not an animal",
		42,
	}
	
	for _, animal := range animals {
		switch v := animal.(type) {
		case Dog:
			fmt.Printf("Found dog: %s\n", v.Name)
		case Bird:
			fmt.Printf("Found bird: %s\n", v.Species)
		case string:
			fmt.Printf("Found string: %s\n", v)
		case int:
			fmt.Printf("Found integer: %d\n", v)
		default:
			fmt.Printf("Unknown type: %T\n", v)
		}
	}
	
	// 面试问题：
	// 1. 类型断言失败会发生什么？
	// 2. 什么时候用单返回值，什么时候用双返回值？
	// 3. 类型断言的性能开销如何？
}

// ================================
// 题目3: 接口组合
// ================================

type Reader interface {
	Read([]byte) (int, error)
}

type Writer interface {
	Write([]byte) (int, error)
}

// 组合接口
type ReadWriter interface {
	Reader
	Writer
}

// 实现组合接口
type Buffer struct {
	data []byte
}

func (b *Buffer) Read(p []byte) (n int, err error) {
	if len(b.data) == 0 {
		return 0, io.EOF
	}
	
	n = copy(p, b.data)
	b.data = b.data[n:]
	return n, nil
}

func (b *Buffer) Write(p []byte) (n int, err error) {
	b.data = append(b.data, p...)
	return len(p), nil
}

func question3() {
	fmt.Println("\n=== 题目3: 接口组合 ===")
	
	buf := &Buffer{}
	
	// 作为Writer使用
	var w Writer = buf
	w.Write([]byte("Hello, World!"))
	
	// 作为Reader使用
	var r Reader = buf
	data := make([]byte, 5)
	n, err := r.Read(data)
	if err == nil {
		fmt.Printf("Read %d bytes: %s\n", n, string(data[:n]))
	}
	
	// 作为ReadWriter使用
	var rw ReadWriter = buf
	rw.Write([]byte("More data"))
	
	// 标准库接口组合示例
	var stringReader io.Reader = strings.NewReader("Hello from reader")
	data2 := make([]byte, 10)
	n2, _ := stringReader.Read(data2)
	fmt.Printf("Standard reader: %s\n", string(data2[:n2]))
	
	// 面试问题：
	// 1. 接口组合的优势是什么？
	// 2. Go标准库中有哪些接口组合的例子？
	// 3. 接口污染是什么意思？
}

// ================================
// 题目4: 空接口的应用
// ================================

func printAny(value interface{}) {
	fmt.Printf("Value: %v, Type: %T\n", value, value)
}

func compareAny(a, b interface{}) bool {
	// 使用反射比较
	return reflect.DeepEqual(a, b)
}

type Person struct {
	Name string
	Age  int
}

func question4() {
	fmt.Println("\n=== 题目4: 空接口应用 ===")
	
	// 空接口可以持有任何类型
	var empty interface{}
	
	empty = 42
	printAny(empty)
	
	empty = "hello"
	printAny(empty)
	
	empty = []int{1, 2, 3}
	printAny(empty)
	
	empty = Person{Name: "Alice", Age: 30}
	printAny(empty)
	
	// 比较不同类型的值
	fmt.Printf("Compare 42 and 42: %t\n", compareAny(42, 42))
	fmt.Printf("Compare 42 and '42': %t\n", compareAny(42, "42"))
	fmt.Printf("Compare slices: %t\n", compareAny([]int{1, 2}, []int{1, 2}))
	
	// JSON-like操作
	data := map[string]interface{}{
		"name":    "Bob",
		"age":     25,
		"hobbies": []interface{}{"reading", "coding", 42},
	}
	
	fmt.Printf("JSON-like data: %+v\n", data)
	
	// 面试问题：
	// 1. 空接口的内部结构是什么？
	// 2. 使用空接口有什么性能影响？
	// 3. 什么时候应该避免使用空接口？
}

// ================================
// 题目5: 接口的零值和nil
// ================================

type Speaker interface {
	Speak() string
}

type Cat struct {
	Name string
}

func (c *Cat) Speak() string {
	if c == nil {
		return "Silent cat"
	}
	return "Meow! I'm " + c.Name
}

func question5() {
	fmt.Println("\n=== 题目5: 接口零值和nil ===")
	
	var s Speaker
	fmt.Printf("Zero interface: %v\n", s)
	fmt.Printf("Is interface nil? %t\n", s == nil)
	
	// nil指针但不是nil接口
	var c *Cat = nil
	s = c // s现在包含nil指针，但s本身不是nil
	
	fmt.Printf("Interface with nil pointer: %v\n", s)
	fmt.Printf("Is interface nil? %t\n", s == nil) // false!
	
	// 调用nil接收者的方法
	fmt.Printf("Nil cat speaks: %s\n", s.Speak())
	
	// 检查接口内部值是否为nil
	if s != nil {
		if reflect.ValueOf(s).IsNil() {
			fmt.Println("Interface contains nil pointer")
		}
	}
	
	// 真正的nil接口
	var nilSpeaker Speaker = nil
	fmt.Printf("True nil interface: %v\n", nilSpeaker)
	fmt.Printf("Is true nil? %t\n", nilSpeaker == nil) // true
	
	// 面试问题：
	// 1. nil接口和包含nil指针的接口有什么区别？
	// 2. 为什么接口比较要小心？
	// 3. 如何正确检查接口是否为真正的nil？
}

// ================================
// 题目6: 方法集和接口实现
// ================================

type Counter struct {
	count int
}

// 值接收者方法
func (c Counter) Get() int {
	return c.count
}

// 指针接收者方法
func (c *Counter) Increment() {
	c.count++
}

// 同时需要值和指针方法的接口
type FullCounter interface {
	Get() int
	Increment()
}

// 只需要值方法的接口
type ReadOnlyCounter interface {
	Get() int
}

func question6() {
	fmt.Println("\n=== 题目6: 方法集 ===")
	
	c := Counter{count: 5}
	
	// 值类型可以实现只有值接收者方法的接口
	var rc ReadOnlyCounter = c
	fmt.Printf("Read-only counter: %d\n", rc.Get())
	
	// 但值类型不能实现有指针接收者方法的接口
	// var fc FullCounter = c  // 编译错误
	
	// 指针类型可以实现两种接口
	var fc FullCounter = &c
	fmt.Printf("Before increment: %d\n", fc.Get())
	fc.Increment()
	fmt.Printf("After increment: %d\n", fc.Get())
	
	// 指针类型也可以实现只有值方法的接口
	var rc2 ReadOnlyCounter = &c
	fmt.Printf("Pointer as read-only: %d\n", rc2.Get())
	
	// 演示方法集规则
	demonstrateMethodSet()
	
	// 面试问题：
	// 1. 值接收者和指针接收者的方法集有什么区别？
	// 2. 什么时候使用值接收者，什么时候使用指针接收者？
	// 3. 接口实现的规则是什么？
}

func demonstrateMethodSet() {
	fmt.Println("\n--- 方法集规则演示 ---")
	
	// T类型的方法集：所有接收者为T的方法
	// *T类型的方法集：所有接收者为T和*T的方法
	
	type T struct {
		value int
	}
	
	func (t T) ValueMethod() {
		fmt.Printf("Value method called with %d\n", t.value)
	}
	
	func (t *T) PointerMethod() {
		fmt.Printf("Pointer method called with %d\n", t.value)
	}
	
	t := T{value: 42}
	
	// 值可以调用两种方法
	t.ValueMethod()    // 直接调用
	t.PointerMethod()  // Go自动取地址调用
	
	// 指针也可以调用两种方法
	pt := &t
	pt.ValueMethod()   // Go自动解引用调用
	pt.PointerMethod() // 直接调用
}

// ================================
// 题目7: 接口设计最佳实践
// ================================

// 好的接口设计：小而专注
type Stringer interface {
	String() string
}

// 不好的接口设计：太大太复杂
type BadInterface interface {
	Method1() string
	Method2() int
	Method3() bool
	Method4() error
	Method5() []byte
}

// 通过组合实现复杂接口
type Formatter interface {
	Stringer
	Format(string) string
}

type Document struct {
	title   string
	content string
}

func (d Document) String() string {
	return fmt.Sprintf("Document: %s", d.title)
}

func (d Document) Format(style string) string {
	switch style {
	case "html":
		return fmt.Sprintf("<h1>%s</h1><p>%s</p>", d.title, d.content)
	case "markdown":
		return fmt.Sprintf("# %s\n\n%s", d.title, d.content)
	default:
		return d.String()
	}
}

func question7() {
	fmt.Println("\n=== 题目7: 接口设计最佳实践 ===")
	
	doc := Document{
		title:   "Go Interfaces",
		content: "Interfaces in Go are implicit and powerful.",
	}
	
	// 作为Stringer使用
	var s Stringer = doc
	fmt.Println(s.String())
	
	// 作为Formatter使用
	var f Formatter = doc
	fmt.Println("HTML:", f.Format("html"))
	fmt.Println("Markdown:", f.Format("markdown"))
	
	// 演示接口隔离原则
	processStringer(doc)
	processFormatter(doc)
	
	// 面试问题：
	// 1. "接受接口，返回结构"的设计原则是什么意思？
	// 2. 如何设计好的接口？
	// 3. 接口隔离原则在Go中如何体现？
}

func processStringer(s Stringer) {
	fmt.Printf("Processing stringer: %s\n", s.String())
}

func processFormatter(f Formatter) {
	fmt.Printf("Processing formatter: %s\n", f.Format("default"))
}

// ================================
// 题目8: 接口的性能考量
// ================================

type FastOperation struct {
	value int
}

func (f FastOperation) Compute() int {
	return f.value * 2
}

func directCall(f FastOperation) int {
	return f.Compute()
}

func interfaceCall(c Computer) int {
	return c.Compute()
}

type Computer interface {
	Compute() int
}

func question8() {
	fmt.Println("\n=== 题目8: 接口性能考量 ===")
	
	op := FastOperation{value: 21}
	
	// 基准测试会显示接口调用比直接调用慢
	const iterations = 1000000
	
	// 直接调用
	start := getTime()
	for i := 0; i < iterations; i++ {
		_ = directCall(op)
	}
	directTime := getTime() - start
	
	// 接口调用
	start = getTime()
	for i := 0; i < iterations; i++ {
		_ = interfaceCall(op)
	}
	interfaceTime := getTime() - start
	
	fmt.Printf("Direct call time: %d ns/op\n", directTime/iterations)
	fmt.Printf("Interface call time: %d ns/op\n", interfaceTime/iterations)
	fmt.Printf("Interface overhead: %.2fx\n", float64(interfaceTime)/float64(directTime))
	
	// 面试问题：
	// 1. 接口调用为什么比直接调用慢？
	// 2. 什么时候需要考虑接口的性能开销？
	// 3. 如何在灵活性和性能之间平衡？
}

func getTime() int64 {
	// 简化的时间获取函数
	return 0 // 实际应该返回纳秒时间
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
