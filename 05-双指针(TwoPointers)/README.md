# 双指针 (Two Pointers) - Go语言实现

## 📝 核心概念
- **基本思想**: 使用两个指针在数组或链表中移动，减少时间复杂度
- **适用场景**: 有序数组查找、数组去重、回文判断、链表操作、滑动窗口
- **时间复杂度**: 通常从O(n²)优化到O(n)
- **空间复杂度**: O(1)

## 🎯 双指针类型

### 1. **对撞指针 (左右指针)**
- 从数组两端向中间移动
- 适用于有序数组的查找问题

### 2. **快慢指针**
- 一个指针移动快，一个移动慢
- 适用于链表环检测、找中点

### 3. **同向指针**
- 两个指针同方向移动
- 适用于滑动窗口、数组处理

## 🔑 解题模式

### 1. **对撞指针模板**
```go
func twoSum(numbers []int, target int) []int {
    left, right := 0, len(numbers)-1
    
    for left < right {
        sum := numbers[left] + numbers[right]
        if sum == target {
            return []int{left + 1, right + 1} // 1-indexed
        } else if sum < target {
            left++
        } else {
            right--
        }
    }
    
    return []int{} // 未找到
}

// 判断回文
func isPalindrome(s string) bool {
    left, right := 0, len(s)-1
    
    for left < right {
        // 跳过非字母数字字符
        for left < right && !isAlphanumeric(s[left]) {
            left++
        }
        for left < right && !isAlphanumeric(s[right]) {
            right--
        }
        
        if toLower(s[left]) != toLower(s[right]) {
            return false
        }
        left++
        right--
    }
    
    return true
}
```

### 2. **快慢指针模板**
```go
// 链表找中点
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

// 检测链表环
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

// 找到环的起始点
func detectCycle(head *ListNode) *ListNode {
    if head == nil || head.Next == nil {
        return nil
    }
    
    // 第一步：找到相遇点
    slow, fast := head, head
    for fast != nil && fast.Next != nil {
        slow = slow.Next
        fast = fast.Next.Next
        if slow == fast {
            break
        }
    }
    
    if fast == nil || fast.Next == nil {
        return nil // 无环
    }
    
    // 第二步：找环起始点
    slow = head
    for slow != fast {
        slow = slow.Next
        fast = fast.Next
    }
    
    return slow
}
```

### 3. **同向指针模板**
```go
// 移除元素
func removeElement(nums []int, val int) int {
    slow := 0
    for fast := 0; fast < len(nums); fast++ {
        if nums[fast] != val {
            nums[slow] = nums[fast]
            slow++
        }
    }
    return slow
}

// 移动零
func moveZeroes(nums []int) {
    slow := 0
    for fast := 0; fast < len(nums); fast++ {
        if nums[fast] != 0 {
            nums[slow], nums[fast] = nums[fast], nums[slow]
            slow++
        }
    }
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [26. 删除有序数组中的重复项](https://leetcode.cn/problems/remove-duplicates-from-sorted-array/) - 同向指针
- [ ] [27. 移除元素](https://leetcode.cn/problems/remove-element/) - 同向指针
- [ ] [125. 验证回文串](https://leetcode.cn/problems/valid-palindrome/) - 对撞指针
- [ ] [141. 环形链表](https://leetcode.cn/problems/linked-list-cycle/) - 快慢指针
- [ ] [167. 两数之和 II - 输入有序数组](https://leetcode.cn/problems/two-sum-ii-input-array-is-sorted/) - 对撞指针
- [ ] [283. 移动零](https://leetcode.cn/problems/move-zeroes/) - 同向指针
- [ ] [344. 反转字符串](https://leetcode.cn/problems/reverse-string/) - 对撞指针
- [ ] [977. 有序数组的平方](https://leetcode.cn/problems/squares-of-a-sorted-array/) - 对撞指针

### 进阶级 (Medium)
- [ ] [11. 盛最多水的容器](https://leetcode.cn/problems/container-with-most-water/) - 对撞指针
- [ ] [15. 三数之和](https://leetcode.cn/problems/3sum/) - 对撞指针+去重
- [ ] [16. 最接近的三数之和](https://leetcode.cn/problems/3sum-closest/) - 对撞指针
- [ ] [18. 四数之和](https://leetcode.cn/problems/4sum/) - 对撞指针
- [ ] [19. 删除链表的倒数第N个结点](https://leetcode.cn/problems/remove-nth-node-from-end-of-list/) - 快慢指针
- [ ] [61. 旋转链表](https://leetcode.cn/problems/rotate-list/) - 快慢指针
- [ ] [75. 颜色分类](https://leetcode.cn/problems/sort-colors/) - 三指针
- [ ] [80. 删除有序数组中的重复项 II](https://leetcode.cn/problems/remove-duplicates-from-sorted-array-ii/) - 同向指针
- [ ] [142. 环形链表 II](https://leetcode.cn/problems/linked-list-cycle-ii/) - 快慢指针
- [ ] [209. 长度最小的子数组](https://leetcode.cn/problems/minimum-size-subarray-sum/) - 滑动窗口
- [ ] [287. 寻找重复数](https://leetcode.cn/problems/find-the-duplicate-number/) - 快慢指针

### 挑战级 (Hard)
- [ ] [42. 接雨水](https://leetcode.cn/problems/trapping-rain-water/) - 对撞指针
- [ ] [76. 最小覆盖子串](https://leetcode.cn/problems/minimum-window-substring/) - 滑动窗口

## 💡 常见技巧

### Go语言双指针实现
```go
// 1. 基本双指针结构
left, right := 0, len(arr)-1
for left < right {
    // 处理逻辑
    if /* 条件 */ {
        left++
    } else {
        right--
    }
}

// 2. 快慢指针遍历
slow, fast := 0, 0
for fast < len(arr) {
    if /* 条件 */ {
        arr[slow] = arr[fast]
        slow++
    }
    fast++
}

// 3. 三指针处理（荷兰国旗问题）
func sortColors(nums []int) {
    left, right := 0, len(nums)-1
    i := 0
    
    for i <= right {
        if nums[i] == 0 {
            nums[i], nums[left] = nums[left], nums[i]
            left++
            i++
        } else if nums[i] == 2 {
            nums[i], nums[right] = nums[right], nums[i]
            right--
            // 注意：这里i不增加，因为交换过来的元素需要重新判断
        } else {
            i++
        }
    }
}
```

### 算法优化技巧
- **对撞指针**: 利用数组有序性，避免嵌套循环
- **快慢指针**: 一次遍历解决链表问题
- **原地操作**: 空间复杂度O(1)的数组处理
- **去重处理**: 在移动指针时跳过重复元素

## ⚠️ 常见陷阱
- **边界条件**: 指针越界检查（left < right, fast < len）
- **无限循环**: 确保每次循环都有指针移动
- **重复元素**: 三数之和等题目需要跳过重复元素
- **链表空指针**: 检查节点是否为nil
- **指针初始化**: 正确设置初始指针位置

## 📊 学习进度
- 完成题目：0 / 20
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **理解三种类型**: 对撞指针、快慢指针、同向指针
2. **掌握移动规律**: 什么时候移动哪个指针
3. **练习边界处理**: 防止指针越界
4. **熟记经典题型**: 两数之和、三数之和、环形链表
5. **结合其他技巧**: 双指针常与排序、哈希表结合使用

## 🔧 实用代码模板

### n数之和通用模板
```go
func nSum(nums []int, target int, n int) [][]int {
    sort.Ints(nums)
    return nSumTarget(nums, target, n, 0)
}

func nSumTarget(nums []int, target, n, start int) [][]int {
    var result [][]int
    sz := len(nums)
    
    if n < 2 || sz < n {
        return result
    }
    
    if n == 2 {
        // 双指针解决2Sum
        left, right := start, sz-1
        for left < right {
            sum := nums[left] + nums[right]
            leftVal, rightVal := nums[left], nums[right]
            
            if sum < target {
                for left < right && nums[left] == leftVal {
                    left++
                }
            } else if sum > target {
                for left < right && nums[right] == rightVal {
                    right--
                }
            } else {
                result = append(result, []int{leftVal, rightVal})
                for left < right && nums[left] == leftVal {
                    left++
                }
                for left < right && nums[right] == rightVal {
                    right--
                }
            }
        }
    } else {
        // 递归解决nSum
        for i := start; i < sz; i++ {
            if i > start && nums[i] == nums[i-1] {
                continue // 跳过重复元素
            }
            sub := nSumTarget(nums, target-nums[i], n-1, i+1)
            for _, arr := range sub {
                result = append(result, append([]int{nums[i]}, arr...))
            }
        }
    }
    
    return result
}
```
