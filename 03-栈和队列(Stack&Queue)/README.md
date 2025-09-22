# 栈和队列 (Stack & Queue) - Go语言实现

## 📝 核心概念
- **栈(Stack)**: 后进先出(LIFO)的数据结构
- **队列(Queue)**: 先进先出(FIFO)的数据结构
- **适用场景**: 递归模拟、括号匹配、表达式求值、BFS、任务调度
- **时间复杂度**: 入栈/出栈/入队/出队 O(1)
- **空间复杂度**: O(n)

## 🏗️ Go语言实现

### 栈的实现
```go
// 使用切片实现栈
type Stack []int

func (s *Stack) Push(val int) {
    *s = append(*s, val)
}

func (s *Stack) Pop() int {
    if len(*s) == 0 {
        panic("stack is empty")
    }
    val := (*s)[len(*s)-1]
    *s = (*s)[:len(*s)-1]
    return val
}

func (s *Stack) Top() int {
    if len(*s) == 0 {
        panic("stack is empty")
    }
    return (*s)[len(*s)-1]
}

func (s *Stack) IsEmpty() bool {
    return len(*s) == 0
}
```

### 队列的实现
```go
// 使用切片实现队列
type Queue []int

func (q *Queue) Enqueue(val int) {
    *q = append(*q, val)
}

func (q *Queue) Dequeue() int {
    if len(*q) == 0 {
        panic("queue is empty")
    }
    val := (*q)[0]
    *q = (*q)[1:]
    return val
}

func (q *Queue) Front() int {
    if len(*q) == 0 {
        panic("queue is empty")
    }
    return (*q)[0]
}

func (q *Queue) IsEmpty() bool {
    return len(*q) == 0
}
```

## 🔑 解题模式

### 1. **单调栈**
```go
// 寻找下一个更大的元素
func nextGreaterElements(nums []int) []int {
    n := len(nums)
    result := make([]int, n)
    stack := []int{} // 存储索引
    
    for i := 0; i < n; i++ {
        result[i] = -1
    }
    
    for i := 0; i < 2*n; i++ {
        // 维护单调递减栈
        for len(stack) > 0 && nums[stack[len(stack)-1]] < nums[i%n] {
            idx := stack[len(stack)-1]
            stack = stack[:len(stack)-1]
            result[idx] = nums[i%n]
        }
        
        if i < n {
            stack = append(stack, i)
        }
    }
    
    return result
}
```

### 2. **括号匹配**
```go
func isValid(s string) bool {
    stack := []rune{}
    pairs := map[rune]rune{
        ')': '(',
        ']': '[',
        '}': '{',
    }
    
    for _, char := range s {
        if char == '(' || char == '[' || char == '{' {
            stack = append(stack, char)
        } else if char == ')' || char == ']' || char == '}' {
            if len(stack) == 0 || stack[len(stack)-1] != pairs[char] {
                return false
            }
            stack = stack[:len(stack)-1]
        }
    }
    
    return len(stack) == 0
}
```

### 3. **BFS模板**
```go
func levelOrder(root *TreeNode) [][]int {
    if root == nil {
        return [][]int{}
    }
    
    var result [][]int
    queue := []*TreeNode{root}
    
    for len(queue) > 0 {
        levelSize := len(queue)
        var level []int
        
        for i := 0; i < levelSize; i++ {
            node := queue[0]
            queue = queue[1:]
            level = append(level, node.Val)
            
            if node.Left != nil {
                queue = append(queue, node.Left)
            }
            if node.Right != nil {
                queue = append(queue, node.Right)
            }
        }
        
        result = append(result, level)
    }
    
    return result
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [20. 有效的括号](https://leetcode.cn/problems/valid-parentheses/) - 栈基础应用
- [ ] [155. 最小栈](https://leetcode.cn/problems/min-stack/) - 设计题
- [ ] [225. 用队列实现栈](https://leetcode.cn/problems/implement-stack-using-queues/) - 数据结构转换
- [ ] [232. 用栈实现队列](https://leetcode.cn/problems/implement-queue-using-stacks/) - 数据结构转换
- [ ] [1047. 删除字符串中的所有相邻重复项](https://leetcode.cn/problems/remove-all-adjacent-duplicates-in-string/) - 栈应用

### 进阶级 (Medium)
- [ ] [71. 简化路径](https://leetcode.cn/problems/simplify-path/) - 栈处理路径
- [ ] [150. 逆波兰表达式求值](https://leetcode.cn/problems/evaluate-reverse-polish-notation/) - 栈计算
- [ ] [394. 字符串解码](https://leetcode.cn/problems/decode-string/) - 栈+递归
- [ ] [739. 每日温度](https://leetcode.cn/problems/daily-temperatures/) - 单调栈
- [ ] [496. 下一个更大元素 I](https://leetcode.cn/problems/next-greater-element-i/) - 单调栈
- [ ] [503. 下一个更大元素 II](https://leetcode.cn/problems/next-greater-element-ii/) - 单调栈+循环数组
- [ ] [622. 设计循环队列](https://leetcode.cn/problems/design-circular-queue/) - 循环队列设计
- [ ] [347. 前 K 个高频元素](https://leetcode.cn/problems/top-k-frequent-elements/) - 优先队列

### 挑战级 (Hard)  
- [ ] [42. 接雨水](https://leetcode.cn/problems/trapping-rain-water/) - 单调栈
- [ ] [84. 柱状图中最大的矩形](https://leetcode.cn/problems/largest-rectangle-in-histogram/) - 单调栈
- [ ] [85. 最大矩形](https://leetcode.cn/problems/maximal-rectangle/) - 单调栈
- [ ] [32. 最长有效括号](https://leetcode.cn/problems/longest-valid-parentheses/) - 栈+动态规划

## 💡 常见技巧

### Go语言特定技巧
```go
// 1. 使用切片模拟栈
stack := []int{}
stack = append(stack, val)           // 入栈
val = stack[len(stack)-1]           // 取栈顶
stack = stack[:len(stack)-1]        // 出栈

// 2. 使用切片模拟队列
queue := []int{}  
queue = append(queue, val)          // 入队
val = queue[0]                      // 取队头
queue = queue[1:]                   // 出队

// 3. 检查栈/队列是否为空
if len(stack) == 0 { /* 栈空 */ }
if len(queue) == 0 { /* 队列空 */ }

// 4. container/list 双端队列
import "container/list"
deque := list.New()
deque.PushBack(val)     // 队尾入队
deque.PushFront(val)    // 队头入队
deque.Remove(deque.Front())  // 队头出队
deque.Remove(deque.Back())   // 队尾出队
```

### 算法模式
- **单调栈**: 维护栈内元素单调性，用于寻找下一个更大/更小元素
- **表达式求值**: 操作数栈+运算符栈
- **递归模拟**: 用栈模拟递归过程
- **BFS层序遍历**: 队列实现广度优先搜索

## ⚠️ 常见陷阱
- **栈/队列溢出**: 检查是否为空再操作
- **切片效率**: 队列频繁出队可能导致性能问题
- **括号匹配**: 注意配对关系和顺序
- **单调栈**: 理解何时入栈、何时出栈
- **循环数组**: 使用取模操作处理环形结构

## 📊 学习进度
- 完成题目：0 / 18
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **理解LIFO和FIFO**: 掌握栈和队列的本质差异
2. **熟练基本操作**: 入栈、出栈、入队、出队
3. **掌握单调栈**: 这是栈最重要的高级应用
4. **学会BFS模板**: 队列是BFS的核心工具
5. **练习设计题**: 用基本数据结构实现复杂功能
