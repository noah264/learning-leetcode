# 滑动窗口 (Sliding Window) - Go语言实现

## 📝 核心概念
- **基本思想**: 维护一个窗口在数组上滑动，动态调整窗口大小
- **适用场景**: 子数组/子字符串问题、连续元素的最值、满足条件的区间
- **时间复杂度**: 从O(n²)优化到O(n)
- **空间复杂度**: O(1)或O(k)

## 🎯 滑动窗口类型

### 1. **固定大小窗口**
- 窗口大小固定不变
- 适用于求固定长度子数组的最值

### 2. **可变大小窗口**
- 窗口大小根据条件动态调整
- 适用于求满足条件的最长/最短子数组

## 🔑 解题模式

### 1. **固定窗口模板**
```go
// 固定大小为k的滑动窗口最大值
func maxSlidingWindow(nums []int, k int) []int {
    if len(nums) == 0 || k == 0 {
        return []int{}
    }
    
    var result []int
    deque := []int{} // 存储索引，维护单调递减
    
    for i := 0; i < len(nums); i++ {
        // 移除窗口外的元素
        for len(deque) > 0 && deque[0] <= i-k {
            deque = deque[1:]
        }
        
        // 维护单调性
        for len(deque) > 0 && nums[deque[len(deque)-1]] <= nums[i] {
            deque = deque[:len(deque)-1]
        }
        
        deque = append(deque, i)
        
        // 窗口形成后记录结果
        if i >= k-1 {
            result = append(result, nums[deque[0]])
        }
    }
    
    return result
}

// 固定窗口平均值
func findMaxAverage(nums []int, k int) float64 {
    sum := 0
    // 计算第一个窗口的和
    for i := 0; i < k; i++ {
        sum += nums[i]
    }
    
    maxSum := sum
    // 滑动窗口
    for i := k; i < len(nums); i++ {
        sum = sum - nums[i-k] + nums[i]
        if sum > maxSum {
            maxSum = sum
        }
    }
    
    return float64(maxSum) / float64(k)
}
```

### 2. **可变窗口模板**
```go
// 最长无重复字符子串
func lengthOfLongestSubstring(s string) int {
    charSet := make(map[byte]bool)
    left := 0
    maxLen := 0
    
    for right := 0; right < len(s); right++ {
        // 收缩窗口直到无重复
        for charSet[s[right]] {
            delete(charSet, s[left])
            left++
        }
        
        charSet[s[right]] = true
        maxLen = max(maxLen, right-left+1)
    }
    
    return maxLen
}

// 最小覆盖子串
func minWindow(s string, t string) string {
    if len(s) < len(t) {
        return ""
    }
    
    // 统计目标字符串的字符频次
    targetMap := make(map[byte]int)
    for i := 0; i < len(t); i++ {
        targetMap[t[i]]++
    }
    
    left := 0
    minLen := len(s) + 1
    minStart := 0
    windowMap := make(map[byte]int)
    required := len(targetMap) // 需要匹配的字符种类数
    formed := 0                // 已经匹配的字符种类数
    
    for right := 0; right < len(s); right++ {
        char := s[right]
        windowMap[char]++
        
        // 检查当前字符是否满足要求
        if count, exists := targetMap[char]; exists && windowMap[char] == count {
            formed++
        }
        
        // 尝试收缩窗口
        for left <= right && formed == required {
            // 更新结果
            if right-left+1 < minLen {
                minLen = right - left + 1
                minStart = left
            }
            
            leftChar := s[left]
            windowMap[leftChar]--
            if count, exists := targetMap[leftChar]; exists && windowMap[leftChar] < count {
                formed--
            }
            
            left++
        }
    }
    
    if minLen == len(s)+1 {
        return ""
    }
    return s[minStart : minStart+minLen]
}
```

### 3. **字符统计窗口**
```go
// 字符替换后的最长重复字符
func characterReplacement(s string, k int) int {
    charCount := make(map[byte]int)
    left := 0
    maxCount := 0 // 窗口内出现次数最多的字符次数
    maxLen := 0
    
    for right := 0; right < len(s); right++ {
        charCount[s[right]]++
        maxCount = max(maxCount, charCount[s[right]])
        
        // 窗口大小 - 最高频次 > k 时需要缩小窗口
        if right-left+1-maxCount > k {
            charCount[s[left]]--
            left++
        }
        
        maxLen = max(maxLen, right-left+1)
    }
    
    return maxLen
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [643. 子数组最大平均数 I](https://leetcode.cn/problems/maximum-average-subarray-i/) - 固定窗口
- [ ] [1456. 定长子串中元音的最大数目](https://leetcode.cn/problems/maximum-number-of-vowels-in-a-substring-of-given-length/) - 固定窗口
- [ ] [1089. 复写零](https://leetcode.cn/problems/duplicate-zeros/) - 数组处理

### 进阶级 (Medium)
- [ ] [3. 无重复字符的最长子串](https://leetcode.cn/problems/longest-substring-without-repeating-characters/) - 可变窗口经典
- [ ] [209. 长度最小的子数组](https://leetcode.cn/problems/minimum-size-subarray-sum/) - 可变窗口
- [ ] [424. 替换后的最长重复字符](https://leetcode.cn/problems/longest-repeating-character-replacement/) - 可变窗口
- [ ] [438. 找到字符串中所有字母异位词](https://leetcode.cn/problems/find-all-anagrams-in-a-string/) - 固定窗口+哈希
- [ ] [567. 字符串的排列](https://leetcode.cn/problems/permutation-in-string/) - 固定窗口
- [ ] [904. 水果成篮](https://leetcode.cn/problems/fruit-into-baskets/) - 可变窗口
- [ ] [1004. 最大连续1的个数 III](https://leetcode.cn/problems/max-consecutive-ones-iii/) - 可变窗口
- [ ] [1208. 尽可能使字符串相等](https://leetcode.cn/problems/get-equal-substrings-within-budget/) - 可变窗口

### 挑战级 (Hard)
- [ ] [76. 最小覆盖子串](https://leetcode.cn/problems/minimum-window-substring/) - 可变窗口经典
- [ ] [239. 滑动窗口最大值](https://leetcode.cn/problems/sliding-window-maximum/) - 固定窗口+单调队列
- [ ] [30. 串联所有单词的子串](https://leetcode.cn/problems/substring-with-concatenation-of-all-words/) - 复杂滑动窗口

## 💡 常见技巧

### 滑动窗口核心框架
```go
func slidingWindow(s string) {
    window := make(map[byte]int)
    left, right := 0, 0
    
    for right < len(s) {
        // 扩大窗口
        c := s[right]
        right++
        // 更新窗口数据
        window[c]++
        
        // 判断是否需要收缩窗口
        for /* 窗口需要收缩的条件 */ {
            // 缩小窗口
            d := s[left]
            left++
            // 更新窗口数据
            window[d]--
            if window[d] == 0 {
                delete(window, d)
            }
        }
        
        // 更新结果
    }
}
```

### Go语言优化技巧
```go
// 1. 字符数组替代map（限ASCII字符）
var charCount [256]int
charCount[s[i]]++

// 2. 使用双端队列优化
import "container/list"
deque := list.New()

// 3. 位运算优化（特定场景）
var mask int
mask |= 1 << (s[i] - 'a')  // 设置位
if mask&(1<<(s[i]-'a')) != 0 { /* 检查位 */ }
```

### 常用辅助函数
```go
func max(a, b int) int {
    if a > b {
        return a
    }
    return b
}

func min(a, b int) int {
    if a < b {
        return a
    }
    return b
}

// 判断两个字符计数是否相等
func isEqual(map1, map2 map[byte]int) bool {
    if len(map1) != len(map2) {
        return false
    }
    for k, v := range map1 {
        if map2[k] != v {
            return false
        }
    }
    return true
}
```

## ⚠️ 常见陷阱
- **窗口边界**: 注意left和right的更新时机
- **重复计算**: 避免重复统计窗口内元素
- **空窗口**: 处理窗口为空的边界情况
- **字符编码**: ASCII vs Unicode字符处理
- **整数溢出**: 大数窗口和计算时注意溢出

## 📊 学习进度
- 完成题目：0 / 12
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **掌握两种模板**: 固定窗口和可变窗口
2. **理解窗口扩缩条件**: 什么时候扩大，什么时候缩小
3. **熟练哈希表操作**: 窗口内元素统计是关键
4. **练习边界处理**: 空字符串、单字符等特殊情况
5. **结合其他算法**: 滑动窗口常与双指针、哈希表结合

## 🔧 通用解题思路

### 固定窗口解题步骤
1. **初始化窗口**: 计算第一个窗口的结果
2. **滑动窗口**: 移除左端元素，添加右端元素
3. **更新结果**: 记录每个窗口的结果
4. **返回答案**: 根据题目要求返回结果

### 可变窗口解题步骤  
1. **扩大窗口**: right指针向右移动，添加元素
2. **判断条件**: 检查当前窗口是否满足/违反条件
3. **收缩窗口**: 不满足条件时，left指针右移
4. **更新结果**: 在合适时机更新最优解
5. **继续迭代**: 直到right指针到达末尾
