# 链表 (LinkedList) - Go语言实现

## 📝 核心概念
- **基本思想**: 通过指针连接的线性数据结构
- **适用场景**: 动态插入删除、内存不连续、大小不固定
- **时间复杂度**: 访问O(n)，搜索O(n)，插入/删除O(1)
- **空间复杂度**: O(n)

## 🏗️ 基础结构定义
```go
// 单链表节点定义
type ListNode struct {
    Val  int
    Next *ListNode
}

// 双链表节点定义  
type DoublyListNode struct {
    Val  int
    Next *DoublyListNode
    Prev *DoublyListNode
}

// 创建链表的辅助函数
func createLinkedList(vals []int) *ListNode {
    if len(vals) == 0 {
        return nil
    }
    
    head := &ListNode{Val: vals[0]}
    current := head
    for i := 1; i < len(vals); i++ {
        current.Next = &ListNode{Val: vals[i]}
        current = current.Next
    }
    return head
}
```

## 🔑 解题模式

### 1. **快慢指针**
```go
// 寻找链表中点
func findMiddle(head *ListNode) *ListNode {
    if head == nil {
        return nil
    }
    
    slow, fast := head, head
    for fast != nil && fast.Next != nil {
        slow = slow.Next
        fast = fast.Next.Next
    }
    return slow
}

// 判断是否有环
func hasCycle(head *ListNode) bool {
    if head == nil || head.Next == nil {
        return false
    }
    
    slow, fast := head, head
    for fast != nil && fast.Next != nil {
        slow = slow.Next
        fast = fast.Next.Next
        if slow == fast {
            return true
        }
    }
    return false
}
```

### 2. **递归处理**
```go
// 递归反转链表
func reverseList(head *ListNode) *ListNode {
    if head == nil || head.Next == nil {
        return head
    }
    
    newHead := reverseList(head.Next)
    head.Next.Next = head
    head.Next = nil
    return newHead
}

// 递归合并两个有序链表
func mergeTwoLists(l1, l2 *ListNode) *ListNode {
    if l1 == nil {
        return l2
    }
    if l2 == nil {
        return l1
    }
    
    if l1.Val <= l2.Val {
        l1.Next = mergeTwoLists(l1.Next, l2)
        return l1
    } else {
        l2.Next = mergeTwoLists(l1, l2.Next)
        return l2
    }
}
```

### 3. **哨兵节点技巧**
```go
// 删除链表中的节点
func removeElements(head *ListNode, val int) *ListNode {
    // 创建哨兵节点
    dummy := &ListNode{Next: head}
    current := dummy
    
    for current.Next != nil {
        if current.Next.Val == val {
            current.Next = current.Next.Next
        } else {
            current = current.Next
        }
    }
    
    return dummy.Next
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [21. 合并两个有序链表](https://leetcode.cn/problems/merge-two-sorted-lists/) - 递归/迭代
- [ ] [83. 删除排序链表中的重复元素](https://leetcode.cn/problems/remove-duplicates-from-sorted-list/) - 指针操作
- [ ] [141. 环形链表](https://leetcode.cn/problems/linked-list-cycle/) - 快慢指针
- [ ] [160. 相交链表](https://leetcode.cn/problems/intersection-of-two-linked-lists/) - 双指针
- [ ] [203. 移除链表元素](https://leetcode.cn/problems/remove-linked-list-elements/) - 哨兵节点
- [ ] [206. 反转链表](https://leetcode.cn/problems/reverse-linked-list/) - 迭代/递归
- [ ] [234. 回文链表](https://leetcode.cn/problems/palindrome-linked-list/) - 快慢指针+反转

### 进阶级 (Medium)
- [ ] [2. 两数相加](https://leetcode.cn/problems/add-two-numbers/) - 链表运算
- [ ] [19. 删除链表的倒数第N个结点](https://leetcode.cn/problems/remove-nth-node-from-end-of-list/) - 双指针
- [ ] [24. 两两交换链表中的节点](https://leetcode.cn/problems/swap-nodes-in-pairs/) - 递归
- [ ] [61. 旋转链表](https://leetcode.cn/problems/rotate-list/) - 环形链表
- [ ] [82. 删除排序链表中的重复元素 II](https://leetcode.cn/problems/remove-duplicates-from-sorted-list-ii/) - 哨兵节点
- [ ] [92. 反转链表 II](https://leetcode.cn/problems/reverse-linked-list-ii/) - 局部反转
- [ ] [142. 环形链表 II](https://leetcode.cn/problems/linked-list-cycle-ii/) - 快慢指针
- [ ] [143. 重排链表](https://leetcode.cn/problems/reorder-list/) - 综合技巧
- [ ] [148. 排序链表](https://leetcode.cn/problems/sort-list/) - 归并排序

### 挑战级 (Hard)
- [ ] [23. 合并K个升序链表](https://leetcode.cn/problems/merge-k-sorted-lists/) - 分治/优先队列
- [ ] [25. K 个一组翻转链表](https://leetcode.cn/problems/reverse-nodes-in-k-group/) - 分组处理

## 💡 常见技巧

### Go语言链表操作
```go
// 1. 遍历链表
func traverseList(head *ListNode) {
    current := head
    for current != nil {
        fmt.Printf("%d -> ", current.Val)
        current = current.Next
    }
    fmt.Println("nil")
}

// 2. 计算链表长度
func getLength(head *ListNode) int {
    length := 0
    current := head
    for current != nil {
        length++
        current = current.Next
    }
    return length
}

// 3. 链表转切片
func linkedListToSlice(head *ListNode) []int {
    var result []int
    current := head
    for current != nil {
        result = append(result, current.Val)
        current = current.Next
    }
    return result
}

// 4. 切片转链表
func sliceToLinkedList(nums []int) *ListNode {
    if len(nums) == 0 {
        return nil
    }
    
    head := &ListNode{Val: nums[0]}
    current := head
    for i := 1; i < len(nums); i++ {
        current.Next = &ListNode{Val: nums[i]}
        current = current.Next
    }
    return head
}
```

### 核心算法模式
- **哨兵节点**: 简化边界条件处理
- **双指针**: 快慢指针解决环问题、找中点
- **递归**: 自然的链表处理方式
- **迭代**: 空间复杂度O(1)的解法

## ⚠️ 常见陷阱
- **空指针访问**: 操作前检查节点是否为nil
- **环形链表**: 可能导致无限循环
- **内存泄漏**: Go有GC，但要注意循环引用
- **边界条件**: 空链表、单节点链表
- **指针丢失**: 修改指针前保存原值

## 📊 学习进度
- 完成题目：0 / 15
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **理解指针概念**: Go的指针相对简单，重点理解引用
2. **画图辅助**: 复杂链表操作时画图分析
3. **掌握递归思维**: 链表天然适合递归处理
4. **熟练基本操作**: 插入、删除、反转
5. **注意边界条件**: 空链表和单节点的特殊处理

## 🔄 常用操作模板
```go
// 迭代反转模板
func reverseIterative(head *ListNode) *ListNode {
    var prev *ListNode
    current := head
    
    for current != nil {
        next := current.Next
        current.Next = prev
        prev = current
        current = next
    }
    
    return prev
}

// 合并有序链表模板
func mergeSorted(l1, l2 *ListNode) *ListNode {
    dummy := &ListNode{}
    current := dummy
    
    for l1 != nil && l2 != nil {
        if l1.Val <= l2.Val {
            current.Next = l1
            l1 = l1.Next
        } else {
            current.Next = l2
            l2 = l2.Next
        }
        current = current.Next
    }
    
    // 连接剩余节点
    if l1 != nil {
        current.Next = l1
    } else {
        current.Next = l2
    }
    
    return dummy.Next
}
```
