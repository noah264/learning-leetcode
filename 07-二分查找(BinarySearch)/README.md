# 二分查找 (Binary Search) - Go语言实现

## 📝 核心概念
- **基本思想**: 在有序数组中通过不断二分区间来查找目标值
- **适用场景**: 有序数组查找、寻找边界、搜索插入位置、峰值查找
- **时间复杂度**: O(log n)
- **空间复杂度**: O(1)

## 🎯 二分查找类型

### 1. **标准二分查找**
- 查找确定目标值
- 返回目标值的索引

### 2. **查找边界**
- 查找第一个/最后一个满足条件的位置
- 处理重复元素

### 3. **条件二分**
- 基于某种条件进行二分
- 寻找满足条件的最值

## 🔑 解题模板

### 1. **标准二分查找**
```go
func binarySearch(nums []int, target int) int {
    left, right := 0, len(nums)-1
    
    for left <= right {
        mid := left + (right-left)/2 // 防止溢出
        
        if nums[mid] == target {
            return mid
        } else if nums[mid] < target {
            left = mid + 1
        } else {
            right = mid - 1
        }
    }
    
    return -1 // 未找到
}
```

### 2. **查找左边界**
```go
func leftBound(nums []int, target int) int {
    left, right := 0, len(nums)
    
    for left < right {
        mid := left + (right-left)/2
        
        if nums[mid] < target {
            left = mid + 1
        } else {
            right = mid
        }
    }
    
    // 检查是否找到target
    if left == len(nums) || nums[left] != target {
        return -1
    }
    
    return left
}
```

### 3. **查找右边界**
```go
func rightBound(nums []int, target int) int {
    left, right := 0, len(nums)
    
    for left < right {
        mid := left + (right-left)/2
        
        if nums[mid] <= target {
            left = mid + 1
        } else {
            right = mid
        }
    }
    
    // 检查是否找到target
    if left == 0 || nums[left-1] != target {
        return -1
    }
    
    return left - 1
}
```

### 4. **搜索插入位置**
```go
func searchInsert(nums []int, target int) int {
    left, right := 0, len(nums)
    
    for left < right {
        mid := left + (right-left)/2
        
        if nums[mid] < target {
            left = mid + 1
        } else {
            right = mid
        }
    }
    
    return left
}
```

### 5. **旋转数组搜索**
```go
func search(nums []int, target int) int {
    left, right := 0, len(nums)-1
    
    for left <= right {
        mid := left + (right-left)/2
        
        if nums[mid] == target {
            return mid
        }
        
        // 判断哪一边是有序的
        if nums[left] <= nums[mid] { // 左半部分有序
            if nums[left] <= target && target < nums[mid] {
                right = mid - 1
            } else {
                left = mid + 1
            }
        } else { // 右半部分有序
            if nums[mid] < target && target <= nums[right] {
                left = mid + 1
            } else {
                right = mid - 1
            }
        }
    }
    
    return -1
}
```

### 6. **寻找峰值**
```go
func findPeakElement(nums []int) int {
    left, right := 0, len(nums)-1
    
    for left < right {
        mid := left + (right-left)/2
        
        if nums[mid] > nums[mid+1] {
            // 峰值在左半部分（包含mid）
            right = mid
        } else {
            // 峰值在右半部分
            left = mid + 1
        }
    }
    
    return left
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [35. 搜索插入位置](https://leetcode.cn/problems/search-insert-position/) - 基础二分
- [ ] [69. x 的平方根](https://leetcode.cn/problems/sqrtx/) - 数值二分
- [ ] [367. 有效的完全平方数](https://leetcode.cn/problems/valid-perfect-square/) - 数值二分
- [ ] [704. 二分查找](https://leetcode.cn/problems/binary-search/) - 标准模板
- [ ] [744. 寻找比目标字母大的最小字母](https://leetcode.cn/problems/find-smallest-letter-greater-than-target/) - 查找边界

### 进阶级 (Medium)
- [ ] [33. 搜索旋转排序数组](https://leetcode.cn/problems/search-in-rotated-sorted-array/) - 旋转数组
- [ ] [34. 在排序数组中查找元素的第一个和最后一个位置](https://leetcode.cn/problems/find-first-and-last-position-of-element-in-sorted-array/) - 边界查找
- [ ] [74. 搜索二维矩阵](https://leetcode.cn/problems/search-a-2d-matrix/) - 二维二分
- [ ] [81. 搜索旋转排序数组 II](https://leetcode.cn/problems/search-in-rotated-sorted-array-ii/) - 重复元素
- [ ] [153. 寻找旋转排序数组中的最小值](https://leetcode.cn/problems/find-minimum-in-rotated-sorted-array/) - 最小值查找
- [ ] [154. 寻找旋转排序数组中的最小值 II](https://leetcode.cn/problems/find-minimum-in-rotated-sorted-array-ii/) - 重复最小值
- [ ] [162. 寻找峰值](https://leetcode.cn/problems/find-peak-element/) - 峰值查找
- [ ] [240. 搜索二维矩阵 II](https://leetcode.cn/problems/search-a-2d-matrix-ii/) - 二维搜索
- [ ] [378. 有序矩阵中第K小的元素](https://leetcode.cn/problems/kth-smallest-element-in-a-sorted-matrix/) - 值域二分
- [ ] [436. 寻找右区间](https://leetcode.cn/problems/find-right-interval/) - 区间二分

### 挑战级 (Hard)
- [ ] [4. 寻找两个正序数组的中位数](https://leetcode.cn/problems/median-of-two-sorted-arrays/) - 双数组二分
- [ ] [410. 分割数组的最大值](https://leetcode.cn/problems/split-array-largest-sum/) - 答案二分
- [ ] [719. 找出第 k 小的距离对](https://leetcode.cn/problems/find-k-th-smallest-pair-distance/) - 值域二分

## 💡 常见技巧

### Go语言二分实现要点
```go
// 1. 防止整数溢出
mid := left + (right-left)/2  // 而不是 (left+right)/2

// 2. 边界处理的三种写法
// 写法一：[left, right]
for left <= right {
    // ...
    if condition {
        left = mid + 1
    } else {
        right = mid - 1
    }
}

// 写法二：[left, right)
for left < right {
    // ...
    if condition {
        left = mid + 1
    } else {
        right = mid
    }
}

// 写法三：(left, right)
for left + 1 < right {
    // ...
    if condition {
        left = mid
    } else {
        right = mid
    }
}
// 最后处理left和right
```

### 二分查找判断条件
```go
// 标准库使用示例
import "sort"

// 查找第一个大于等于target的位置
pos := sort.SearchInts(nums, target)

// 自定义二分条件
pos := sort.Search(len(nums), func(i int) bool {
    return nums[i] >= target
})
```

## ⚠️ 常见陷阱
- **整数溢出**: 使用`mid = left + (right-left)/2`
- **死循环**: 注意边界更新，确保区间缩小
- **边界条件**: 分清楚开区间还是闭区间
- **重复元素**: 处理数组中有重复元素的情况
- **浮点精度**: 浮点数二分需要注意精度问题

## 📊 学习进度
- 完成题目：0 / 16
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **掌握模板**: 熟记三种边界处理方式
2. **理解不变量**: 明确每次循环的搜索区间
3. **画图分析**: 复杂问题画图理解区间变化
4. **练习变式**: 旋转数组、二维数组、值域二分
5. **注意细节**: 边界条件和循环终止条件

## 🔧 实用代码模板

### 万能二分模板
```go
// 查找满足条件的最小值
func binarySearchMin(check func(int) bool, left, right int) int {
    for left < right {
        mid := left + (right-left)/2
        if check(mid) {
            right = mid
        } else {
            left = mid + 1
        }
    }
    return left
}

// 查找满足条件的最大值
func binarySearchMax(check func(int) bool, left, right int) int {
    for left < right {
        mid := left + (right-left+1)/2 // 注意这里加1
        if check(mid) {
            left = mid
        } else {
            right = mid - 1
        }
    }
    return left
}
```

### 浮点数二分模板
```go
func binarySearchFloat(check func(float64) bool, left, right float64, eps float64) float64 {
    for right-left > eps {
        mid := (left + right) / 2
        if check(mid) {
            right = mid
        } else {
            left = mid
        }
    }
    return left
}
```

### 二维数组二分
```go
func searchMatrix(matrix [][]int, target int) bool {
    if len(matrix) == 0 || len(matrix[0]) == 0 {
        return false
    }
    
    rows, cols := len(matrix), len(matrix[0])
    left, right := 0, rows*cols-1
    
    for left <= right {
        mid := left + (right-left)/2
        midValue := matrix[mid/cols][mid%cols]
        
        if midValue == target {
            return true
        } else if midValue < target {
            left = mid + 1
        } else {
            right = mid - 1
        }
    }
    
    return false
}
```
