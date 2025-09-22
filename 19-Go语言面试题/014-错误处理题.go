/**
 * Go语言面试题 - 错误处理篇
 * 难度：🟡 进阶级
 * 主题：error接口、panic/recover、错误包装、最佳实践
 */

package main

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

// ================================
// 题目1: error接口基础
// ================================

// 自定义错误类型
type ValidationError struct {
	Field   string
	Message string
}

func (v ValidationError) Error() string {
	return fmt.Sprintf("validation failed for field '%s': %s", v.Field, v.Message)
}

// 函数返回错误
func validateAge(age int) error {
	if age < 0 {
		return ValidationError{
			Field:   "age",
			Message: "cannot be negative",
		}
	}
	if age > 150 {
		return ValidationError{
			Field:   "age", 
			Message: "unrealistic age value",
		}
	}
	return nil
}

func question1() {
	fmt.Println("=== 题目1: error接口基础 ===")
	
	// 正常情况
	if err := validateAge(25); err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Println("Age is valid")
	}
	
	// 错误情况
	if err := validateAge(-5); err != nil {
		fmt.Printf("Error: %v\n", err)
		
		// 类型断言获取详细信息
		if ve, ok := err.(ValidationError); ok {
			fmt.Printf("Field: %s, Message: %s\n", ve.Field, ve.Message)
		}
	}
	
	// 使用errors.New创建简单错误
	simpleError := errors.New("this is a simple error")
	fmt.Printf("Simple error: %v\n", simpleError)
	
	// 面试问题：
	// 1. error接口的定义是什么？
	// 2. 如何创建自定义错误类型？
	// 3. nil error表示什么？
}

// ================================
// 题目2: 错误处理模式
// ================================

func readFile(filename string) ([]byte, error) {
	// 模拟文件读取
	if filename == "" {
		return nil, errors.New("filename cannot be empty")
	}
	
	if filename == "notfound.txt" {
		return nil, os.ErrNotExist
	}
	
	return []byte("file content"), nil
}

func processFile(filename string) error {
	data, err := readFile(filename)
	if err != nil {
		// 错误传播
		return fmt.Errorf("failed to read file %s: %w", filename, err)
	}
	
	fmt.Printf("File content: %s\n", string(data))
	return nil
}

func question2() {
	fmt.Println("\n=== 题目2: 错误处理模式 ===")
	
	// 成功情况
	if err := processFile("example.txt"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	
	// 错误情况1：空文件名
	if err := processFile(""); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	
	// 错误情况2：文件不存在
	if err := processFile("notfound.txt"); err != nil {
		fmt.Printf("Error: %v\n", err)
		
		// 使用errors.Is检查错误类型
		if errors.Is(err, os.ErrNotExist) {
			fmt.Println("File does not exist")
		}
	}
	
	// 面试问题：
	// 1. 什么时候使用fmt.Errorf包装错误？
	// 2. %w动词和%v动词的区别是什么？
	// 3. 如何检查错误链中的特定错误？
}

// ================================
// 题目3: panic和recover
// ================================

func riskyFunction(input string) (result string, err error) {
	// 使用defer和recover捕获panic
	defer func() {
		if r := recover(); r != nil {
			// 将panic转换为错误
			err = fmt.Errorf("panic recovered: %v", r)
		}
	}()
	
	// 模拟可能panic的操作
	if input == "panic" {
		panic("something went wrong")
	}
	
	if input == "" {
		return "", errors.New("empty input")
	}
	
	return "processed: " + input, nil
}

func causeStackOverflow(n int) {
	if n == 0 {
		panic("stack overflow simulation")
	}
	causeStackOverflow(n - 1)
}

func question3() {
	fmt.Println("\n=== 题目3: panic和recover ===")
	
	// 正常情况
	result, err := riskyFunction("hello")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Result: %s\n", result)
	}
	
	// 返回错误的情况
	result, err = riskyFunction("")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	
	// panic情况被recover捕获
	result, err = riskyFunction("panic")
	if err != nil {
		fmt.Printf("Recovered error: %v\n", err)
	}
	
	// 演示defer中的recover
	func() {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("Recovered from panic: %v\n", r)
			}
		}()
		
		// causeStackOverflow(5) // 会导致panic
		fmt.Println("This will not panic")
	}()
	
	fmt.Println("Program continues...")
	
	// 面试问题：
	// 1. panic和recover的使用场景是什么？
	// 2. recover只能在defer中使用吗？
	// 3. 什么时候应该让程序panic？
}

// ================================
// 题目4: 错误包装和解包
// ================================

type NetworkError struct {
	Op  string
	Err error
}

func (n NetworkError) Error() string {
	return fmt.Sprintf("network error in %s: %v", n.Op, n.Err)
}

func (n NetworkError) Unwrap() error {
	return n.Err
}

type TimeoutError struct{}

func (TimeoutError) Error() string {
	return "operation timed out"
}

func (TimeoutError) Timeout() bool {
	return true
}

func connectToServer() error {
	// 模拟网络超时
	timeoutErr := TimeoutError{}
	
	// 包装错误
	return NetworkError{
		Op:  "connect",
		Err: timeoutErr,
	}
}

func question4() {
	fmt.Println("\n=== 题目4: 错误包装和解包 ===")
	
	err := connectToServer()
	fmt.Printf("Original error: %v\n", err)
	
	// 使用errors.Is检查包装的错误
	var timeoutErr TimeoutError
	if errors.As(err, &timeoutErr) {
		fmt.Println("Found timeout error in chain")
		fmt.Printf("Is timeout: %t\n", timeoutErr.Timeout())
	}
	
	// 使用errors.Unwrap手动解包
	if unwrapped := errors.Unwrap(err); unwrapped != nil {
		fmt.Printf("Unwrapped error: %v\n", unwrapped)
	}
	
	// 多层包装
	wrappedErr := fmt.Errorf("service unavailable: %w", err)
	fmt.Printf("Wrapped again: %v\n", wrappedErr)
	
	// 仍然可以找到底层的错误
	if errors.As(wrappedErr, &timeoutErr) {
		fmt.Println("Still found timeout error after multiple wrapping")
	}
	
	// 面试问题：
	// 1. errors.Is和errors.As的区别是什么？
	// 2. 如何实现自定义的错误包装？
	// 3. 错误链有什么好处？
}

// ================================
// 题目5: 错误处理最佳实践
// ================================

type User struct {
	ID   int
	Name string
	Age  int
}

type UserService struct{}

// 好的错误处理：详细的错误信息
func (us UserService) GetUser(id int) (*User, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid user ID: %d", id)
	}
	
	// 模拟数据库错误
	if id == 999 {
		return nil, fmt.Errorf("failed to get user %d: %w", id, errors.New("database connection failed"))
	}
	
	// 模拟用户不存在
	if id == 404 {
		return nil, fmt.Errorf("user not found: ID %d", id)
	}
	
	return &User{ID: id, Name: "John", Age: 30}, nil
}

// 错误的做法：忽略错误
func badParseInt(s string) int {
	i, _ := strconv.Atoi(s) // 忽略错误！
	return i
}

// 好的做法：适当处理错误
func goodParseInt(s string) (int, error) {
	i, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("failed to parse integer from '%s': %w", s, err)
	}
	return i, nil
}

func question5() {
	fmt.Println("\n=== 题目5: 错误处理最佳实践 ===")
	
	us := UserService{}
	
	// 正常情况
	user, err := us.GetUser(1)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("User: %+v\n", user)
	}
	
	// 错误情况
	testCases := []int{0, 404, 999}
	for _, id := range testCases {
		_, err := us.GetUser(id)
		if err != nil {
			fmt.Printf("Error getting user %d: %v\n", id, err)
		}
	}
	
	// 对比好坏的错误处理
	fmt.Println("\n--- 对比错误处理方式 ---")
	
	// 坏的方式
	result1 := badParseInt("abc")
	fmt.Printf("Bad parse result: %d\n", result1) // 得到0，但不知道是否出错
	
	// 好的方式
	result2, err := goodParseInt("abc")
	if err != nil {
		fmt.Printf("Good parse error: %v\n", err)
	} else {
		fmt.Printf("Good parse result: %d\n", result2)
	}
	
	// 面试问题：
	// 1. 什么时候可以忽略错误？
	// 2. 如何设计好的错误信息？
	// 3. 错误处理对程序性能有什么影响？
}

// ================================
// 题目6: 错误聚合和批处理
// ================================

type MultiError struct {
	Errors []error
}

func (m MultiError) Error() string {
	if len(m.Errors) == 0 {
		return "no errors"
	}
	if len(m.Errors) == 1 {
		return m.Errors[0].Error()
	}
	
	result := fmt.Sprintf("multiple errors (%d): ", len(m.Errors))
	for i, err := range m.Errors {
		if i > 0 {
			result += "; "
		}
		result += err.Error()
	}
	return result
}

func processItems(items []string) error {
	var multiErr MultiError
	
	for i, item := range items {
		if item == "" {
			multiErr.Errors = append(multiErr.Errors, 
				fmt.Errorf("item %d is empty", i))
		}
		if len(item) > 10 {
			multiErr.Errors = append(multiErr.Errors,
				fmt.Errorf("item %d is too long: '%s'", i, item))
		}
	}
	
	if len(multiErr.Errors) > 0 {
		return multiErr
	}
	
	fmt.Printf("All %d items processed successfully\n", len(items))
	return nil
}

func question6() {
	fmt.Println("\n=== 题目6: 错误聚合 ===")
	
	// 测试数据
	testItems := []string{
		"good",
		"", // 空字符串错误
		"also good",
		"this is too long string", // 太长错误
		"ok",
		"", // 另一个空字符串错误
	}
	
	err := processItems(testItems)
	if err != nil {
		fmt.Printf("Processing errors: %v\n", err)
		
		// 检查是否为多重错误
		if multiErr, ok := err.(MultiError); ok {
			fmt.Printf("Found %d individual errors:\n", len(multiErr.Errors))
			for i, individualErr := range multiErr.Errors {
				fmt.Printf("  %d. %v\n", i+1, individualErr)
			}
		}
	}
	
	// 测试无错误情况
	goodItems := []string{"item1", "item2", "item3"}
	err = processItems(goodItems)
	if err != nil {
		fmt.Printf("Unexpected error: %v\n", err)
	}
	
	// 面试问题：
	// 1. 什么时候需要聚合错误？
	// 2. 如何设计多重错误类型？
	// 3. 错误聚合的优缺点是什么？
}

// ================================
// 题目7: 错误处理和日志
// ================================

func criticalOperation() error {
	// 模拟关键操作失败
	return errors.New("critical system failure")
}

func handleCriticalError(operation string, err error) {
	if err != nil {
		// 记录错误日志
		log.Printf("CRITICAL ERROR in %s: %v", operation, err)
		
		// 可能需要发送告警、重试等
		fmt.Printf("Alert sent for critical error in %s\n", operation)
	}
}

func question7() {
	fmt.Println("\n=== 题目7: 错误处理和日志 ===")
	
	// 设置日志格式
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	
	err := criticalOperation()
	handleCriticalError("database_connection", err)
	
	// 不同级别的错误处理
	errors := []struct {
		level string
		err   error
	}{
		{"INFO", nil},
		{"WARN", errors.New("non-critical issue")},
		{"ERROR", errors.New("serious problem")},
		{"FATAL", errors.New("system cannot continue")},
	}
	
	for _, e := range errors {
		if e.err != nil {
			switch e.level {
			case "WARN":
				log.Printf("WARNING: %v", e.err)
			case "ERROR":
				log.Printf("ERROR: %v", e.err)
			case "FATAL":
				log.Printf("FATAL: %v", e.err)
				// 在实际应用中可能会调用 os.Exit(1)
			}
		} else {
			log.Printf("INFO: Operation successful")
		}
	}
	
	// 面试问题：
	// 1. 如何在错误处理中集成日志？
	// 2. 不同级别的错误应该如何处理？
	// 3. 什么时候应该让程序退出？
}

// ================================
// 题目8: 错误处理性能考量
// ================================

func expensiveOperation() error {
	// 模拟可能失败的昂贵操作
	return nil
}

func cheapCheck() bool {
	// 快速检查，避免昂贵操作
	return true
}

func optimizedFunction() error {
	// 先做快速检查
	if !cheapCheck() {
		return errors.New("pre-check failed")
	}
	
	// 再做昂贵操作
	return expensiveOperation()
}

func question8() {
	fmt.Println("\n=== 题目8: 错误处理性能 ===")
	
	// 错误处理不应该影响正常流程的性能
	const iterations = 1000000
	
	// 测试正常情况下的性能
	start := int64(0) // 简化的时间测量
	for i := 0; i < iterations; i++ {
		_ = optimizedFunction()
	}
	normalTime := int64(0) - start
	
	fmt.Printf("Normal case performance: %d ns/op\n", normalTime/iterations)
	
	// 演示错误创建的开销
	for i := 0; i < 5; i++ {
		err := fmt.Errorf("error number %d with stack trace", i)
		_ = err
	}
	
	fmt.Println("Error objects created (check memory usage)")
	
	// 面试问题：
	// 1. 错误处理对性能有什么影响？
	// 2. 如何减少错误处理的性能开销？
	// 3. 什么时候需要考虑错误处理的性能？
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
