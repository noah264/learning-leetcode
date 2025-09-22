# 数组 (Array) - Go语言实现

## 📝 核心概念
- **基本思想**: 线性数据结构，元素在内存中连续存储
- **适用场景**: 随机访问、顺序遍历、空间效率要求高
- **时间复杂度**: 访问O(1)，搜索O(n)，插入/删除O(n)  
- **空间复杂度**: O(n)

## 🔑 解题模式

### 1. **双指针技巧**
```go
// 对撞指针
func twoSum(nums []int, target int) []int {
    left, right := 0, len(nums)-1
    for left < right {
        sum := nums[left] + nums[right]
        if sum == target {
            return []int{left, right}
        } else if sum < target {
            left++
        } else {
            right--
        }
    }
    return nil
}
```

### 2. **滑动窗口**
```go
// 固定大小滑动窗口
func maxAverage(nums []int, k int) float64 {
    sum := 0
    for i := 0; i < k; i++ {
        sum += nums[i]
    }
    
    maxSum := sum
    for i := k; i < len(nums); i++ {
        sum = sum - nums[i-k] + nums[i]
        if sum > maxSum {
            maxSum = sum
        }
    }
    return float64(maxSum) / float64(k)
}
```

### 3. **原地算法**
```go
// 原地移除元素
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
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [1. 两数之和](https://leetcode.cn/problems/two-sum/) - 哈希表经典题
- [ ] [26. 删除有序数组中的重复项](https://leetcode.cn/problems/remove-duplicates-from-sorted-array/) - 双指针
- [ ] [27. 移除元素](https://leetcode.cn/problems/remove-element/) - 双指针
- [ ] [35. 搜索插入位置](https://leetcode.cn/problems/search-insert-position/) - 二分查找
- [ ] [53. 最大子数组和](https://leetcode.cn/problems/maximum-subarray/) - 动态规划/贪心
- [ ] [66. 加一](https://leetcode.cn/problems/plus-one/) - 数组操作
- [ ] [88. 合并两个有序数组](https://leetcode.cn/problems/merge-sorted-array/) - 双指针
- [ ] [121. 买卖股票的最佳时机](https://leetcode.cn/problems/best-time-to-buy-and-sell-stock/) - 动态规划

### 进阶级 (Medium)  
- [ ] [11. 盛最多水的容器](https://leetcode.cn/problems/container-with-most-water/) - 双指针
- [ ] [15. 三数之和](https://leetcode.cn/problems/3sum/) - 双指针+哈希
- [ ] [33. 搜索旋转排序数组](https://leetcode.cn/problems/search-in-rotated-sorted-array/) - 二分查找
- [ ] [56. 合并区间](https://leetcode.cn/problems/merge-intervals/) - 区间处理
- [ ] [75. 颜色分类](https://leetcode.cn/problems/sort-colors/) - 三指针
- [ ] [152. 乘积最大子数组](https://leetcode.cn/problems/maximum-product-subarray/) - 动态规划
- [ ] [238. 除自身以外数组的乘积](https://leetcode.cn/problems/product-of-array-except-self/) - 数学技巧
- [ ] [287. 寻找重复数](https://leetcode.cn/problems/find-the-duplicate-number/) - 快慢指针

### 挑战级 (Hard)
- [ ] [41. 缺失的第一个正数](https://leetcode.cn/problems/first-missing-positive/) - 原地哈希
- [ ] [42. 接雨水](https://leetcode.cn/problems/trapping-rain-water/) - 双指针/栈
- [ ] [84. 柱状图中最大的矩形](https://leetcode.cn/problems/largest-rectangle-in-histogram/) - 单调栈

## 💡 常见技巧

### Go语言特定技巧
```go
// 1. 切片操作
nums := []int{1, 2, 3, 4, 5}
// 删除索引i的元素
nums = append(nums[:i], nums[i+1:]...)
// 在索引i处插入元素val
nums = append(nums[:i], append([]int{val}, nums[i:]...)...)

// 2. 排序
import "sort"
sort.Ints(nums)                    // 升序
sort.Sort(sort.Reverse(sort.IntSlice(nums))) // 降序

// 3. 二分查找
import "sort"
index := sort.SearchInts(nums, target)  // 返回插入位置

// 4. 最值
func max(a, b int) int {
    if a > b { return a }
    return b
}

func min(a, b int) int {
    if a < b { return a }  
    return b
}
```

### 算法模式
- **前缀和**: 快速计算区间和
- **差分数组**: 快速区间更新
- **单调栈**: 寻找下一个更大/更小元素
- **哈希表**: O(1)查找，去重，计数

## ⚠️ 常见陷阱
- **数组越界**: 访问前检查索引范围
- **整数溢出**: 大数相加可能溢出
- **空数组处理**: 长度为0的特殊情况
- **重复元素**: 是否需要考虑重复值
- **有序性假设**: 注意题目是否保证数组有序

## 📊 学习进度
- 完成题目：0 / 20
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **先掌握基础**: 遍历、查找、插入、删除
2. **熟练双指针**: 对撞指针、快慢指针、滑动窗口
3. **理解原地算法**: 空间复杂度O(1)的技巧
4. **练习边界处理**: 空数组、单元素数组
5. **结合其他算法**: 排序、二分查找、动态规划
