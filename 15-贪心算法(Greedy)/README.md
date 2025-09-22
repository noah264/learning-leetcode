# 贪心算法 (Greedy Algorithm) - Go语言实现

## 📝 核心概念
- **基本思想**: 在每一步选择中都选择当前状态下的局部最优解，期望通过局部最优达到全局最优
- **适用场景**: 具有贪心选择性质和最优子结构的优化问题
- **时间复杂度**: 通常是O(n log n)或O(n)
- **空间复杂度**: 通常是O(1)或O(n)

## 🎯 贪心算法特点

### 核心性质
1. **贪心选择性质**: 全局最优解可以通过一系列局部最优选择达到
2. **最优子结构**: 问题的最优解包含子问题的最优解
3. **无后效性**: 每个阶段的选择不依赖于未来的选择

### 解题思路
1. **建立数学模型**: 描述最优化问题
2. **拆分子问题**: 将问题分解为若干子问题  
3. **制定贪心策略**: 确定选择标准
4. **证明贪心选择**: 验证局部最优能达到全局最优

## 🔑 经典贪心问题

### 1. **区间调度问题**

#### 活动选择问题
```go
type Activity struct {
    start int
    end   int
}

func activitySelection(activities []Activity) int {
    if len(activities) == 0 {
        return 0
    }
    
    // 按结束时间排序
    sort.Slice(activities, func(i, j int) bool {
        return activities[i].end < activities[j].end
    })
    
    count := 1
    lastEnd := activities[0].end
    
    for i := 1; i < len(activities); i++ {
        if activities[i].start >= lastEnd {
            count++
            lastEnd = activities[i].end
        }
    }
    
    return count
}
```

#### 无重叠区间
```go
func eraseOverlapIntervals(intervals [][]int) int {
    if len(intervals) <= 1 {
        return 0
    }
    
    // 按结束时间排序
    sort.Slice(intervals, func(i, j int) bool {
        return intervals[i][1] < intervals[j][1]
    })
    
    keep := 1
    end := intervals[0][1]
    
    for i := 1; i < len(intervals); i++ {
        if intervals[i][0] >= end {
            keep++
            end = intervals[i][1]
        }
    }
    
    return len(intervals) - keep
}
```

### 2. **贪心排序问题**

#### 分发饼干
```go
func findContentChildren(g []int, s []int) int {
    sort.Ints(g) // 孩子的胃口
    sort.Ints(s) // 饼干的大小
    
    child := 0
    cookie := 0
    
    for child < len(g) && cookie < len(s) {
        if s[cookie] >= g[child] {
            child++
        }
        cookie++
    }
    
    return child
}
```

#### 摆动序列
```go
func wiggleMaxLength(nums []int) int {
    if len(nums) <= 1 {
        return len(nums)
    }
    
    up := 1   // 以上升结尾的最长摆动序列长度
    down := 1 // 以下降结尾的最长摆动序列长度
    
    for i := 1; i < len(nums); i++ {
        if nums[i] > nums[i-1] {
            up = down + 1
        } else if nums[i] < nums[i-1] {
            down = up + 1
        }
    }
    
    return max(up, down)
}
```

### 3. **股票交易问题**

#### 买卖股票的最佳时机 II
```go
func maxProfit(prices []int) int {
    profit := 0
    
    for i := 1; i < len(prices); i++ {
        // 只要今天价格比昨天高就交易
        if prices[i] > prices[i-1] {
            profit += prices[i] - prices[i-1]
        }
    }
    
    return profit
}
```

### 4. **跳跃游戏**

#### 跳跃游戏
```go
func canJump(nums []int) bool {
    maxReach := 0
    
    for i := 0; i < len(nums); i++ {
        // 如果当前位置无法到达，返回false
        if i > maxReach {
            return false
        }
        
        // 更新最远能到达的位置
        maxReach = max(maxReach, i+nums[i])
        
        // 如果已经能到达最后一个位置
        if maxReach >= len(nums)-1 {
            return true
        }
    }
    
    return maxReach >= len(nums)-1
}
```

#### 跳跃游戏 II
```go
func jump(nums []int) int {
    if len(nums) <= 1 {
        return 0
    }
    
    jumps := 0
    currentMax := 0  // 当前跳跃能到达的最远位置
    nextMax := 0     // 下一跳能到达的最远位置
    
    for i := 0; i < len(nums)-1; i++ {
        nextMax = max(nextMax, i+nums[i])
        
        // 到达当前跳跃的边界，必须跳跃
        if i == currentMax {
            jumps++
            currentMax = nextMax
        }
    }
    
    return jumps
}
```

### 5. **加油站问题**
```go
func canCompleteCircuit(gas []int, cost []int) int {
    totalTank := 0
    currentTank := 0
    startingStation := 0
    
    for i := 0; i < len(gas); i++ {
        totalTank += gas[i] - cost[i]
        currentTank += gas[i] - cost[i]
        
        // 如果油箱空了，从下一个加油站重新开始
        if currentTank < 0 {
            startingStation = i + 1
            currentTank = 0
        }
    }
    
    // 如果总的油量大于等于总的消耗，则一定有解
    if totalTank >= 0 {
        return startingStation
    } else {
        return -1
    }
}
```

### 6. **任务调度问题**

#### 任务调度器
```go
func leastInterval(tasks []byte, n int) int {
    // 统计每个任务的频率
    freq := make([]int, 26)
    maxFreq := 0
    
    for _, task := range tasks {
        freq[task-'A']++
        maxFreq = max(maxFreq, freq[task-'A'])
    }
    
    // 计算有多少个任务达到最高频率
    maxCount := 0
    for _, f := range freq {
        if f == maxFreq {
            maxCount++
        }
    }
    
    // 计算最少时间
    partCount := maxFreq - 1
    partLength := n - (maxCount - 1)
    emptySlots := partCount * partLength
    availableTasks := len(tasks) - maxFreq*maxCount
    idles := max(0, emptySlots-availableTasks)
    
    return len(tasks) + idles
}
```

### 7. **分配问题**

#### 分发糖果
```go
func candy(ratings []int) int {
    n := len(ratings)
    if n == 0 {
        return 0
    }
    
    candies := make([]int, n)
    for i := range candies {
        candies[i] = 1
    }
    
    // 从左到右扫描
    for i := 1; i < n; i++ {
        if ratings[i] > ratings[i-1] {
            candies[i] = candies[i-1] + 1
        }
    }
    
    // 从右到左扫描
    for i := n - 2; i >= 0; i-- {
        if ratings[i] > ratings[i+1] {
            candies[i] = max(candies[i], candies[i+1]+1)
        }
    }
    
    total := 0
    for _, candy := range candies {
        total += candy
    }
    
    return total
}
```

### 8. **字符串构造问题**

#### 移掉K位数字
```go
func removeKdigits(num string, k int) string {
    stack := []byte{}
    
    for i := 0; i < len(num); i++ {
        // 如果当前数字比栈顶小且还需要移除数字，则移除栈顶
        for len(stack) > 0 && k > 0 && stack[len(stack)-1] > num[i] {
            stack = stack[:len(stack)-1]
            k--
        }
        
        stack = append(stack, num[i])
    }
    
    // 如果还需要移除数字，从末尾移除
    for k > 0 {
        stack = stack[:len(stack)-1]
        k--
    }
    
    // 移除前导零
    start := 0
    for start < len(stack) && stack[start] == '0' {
        start++
    }
    
    if start == len(stack) {
        return "0"
    }
    
    return string(stack[start:])
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [455. 分发饼干](https://leetcode.cn/problems/assign-cookies/) - 贪心入门
- [ ] [860. 柠檬水找零](https://leetcode.cn/problems/lemonade-change/) - 简单贪心
- [ ] [1221. 分割平衡字符串](https://leetcode.cn/problems/split-a-string-in-balanced-strings/) - 字符串贪心

### 进阶级 (Medium)
- [ ] [11. 盛最多水的容器](https://leetcode.cn/problems/container-with-most-water/) - 双指针贪心
- [ ] [45. 跳跃游戏 II](https://leetcode.cn/problems/jump-game-ii/) - 跳跃贪心
- [ ] [55. 跳跃游戏](https://leetcode.cn/problems/jump-game/) - 贪心判断
- [ ] [122. 买卖股票的最佳时机 II](https://leetcode.cn/problems/best-time-to-buy-and-sell-stock-ii/) - 股票贪心
- [ ] [134. 加油站](https://leetcode.cn/problems/gas-station/) - 环形贪心
- [ ] [376. 摆动序列](https://leetcode.cn/problems/wiggle-subsequence/) - 序列贪心
- [ ] [402. 移掉K位数字](https://leetcode.cn/problems/remove-k-digits/) - 单调栈贪心
- [ ] [435. 无重叠区间](https://leetcode.cn/problems/non-overlapping-intervals/) - 区间贪心
- [ ] [452. 用最少数量的箭引爆气球](https://leetcode.cn/problems/minimum-number-of-arrows-to-burst-balloons/) - 区间贪心
- [ ] [621. 任务调度器](https://leetcode.cn/problems/task-scheduler/) - 调度贪心
- [ ] [646. 最长数对链](https://leetcode.cn/problems/maximum-length-of-pair-chain/) - 区间贪心
- [ ] [714. 买卖股票的最佳时机含手续费](https://leetcode.cn/problems/best-time-to-buy-and-sell-stock-with-transaction-fee/) - 股票贪心

### 挑战级 (Hard)
- [ ] [135. 分发糖果](https://leetcode.cn/problems/candy/) - 复杂贪心
- [ ] [316. 去除重复字母](https://leetcode.cn/problems/remove-duplicate-letters/) - 单调栈贪心
- [ ] [321. 拼接最大数](https://leetcode.cn/problems/create-maximum-number/) - 复杂构造贪心

## 💡 贪心算法技巧

### 1. **排序贪心**
```go
// 根据某种规则排序后进行贪心选择
func greedyWithSort(items []Item) int {
    // 关键：选择合适的排序标准
    sort.Slice(items, func(i, j int) bool {
        // 自定义排序规则
        return items[i].某个属性 < items[j].某个属性
    })
    
    result := 0
    for _, item := range items {
        // 贪心选择
        if 满足条件 {
            result += 处理(item)
        }
    }
    
    return result
}
```

### 2. **双指针贪心**
```go
func greedyTwoPointers(arr []int) int {
    left, right := 0, len(arr)-1
    result := 0
    
    for left < right {
        if 某种条件 {
            // 贪心选择左侧
            result += process(arr[left])
            left++
        } else {
            // 贪心选择右侧
            result += process(arr[right])
            right--
        }
    }
    
    return result
}
```

### 3. **状态贪心**
```go
func greedyWithState(nums []int) int {
    state1 := 初始状态1
    state2 := 初始状态2
    
    for _, num := range nums {
        newState1 := max(state1, 基于num的选择1)
        newState2 := max(state2, 基于num的选择2)
        
        state1, state2 = newState1, newState2
    }
    
    return max(state1, state2)
}
```

## ⚠️ 常见陷阱
- **贪心策略错误**: 局部最优不一定导致全局最优
- **排序标准**: 选择错误的排序标准会导致错误结果
- **边界条件**: 特殊情况的处理
- **证明贪心性**: 需要数学证明贪心选择的正确性
- **反例检验**: 构造反例验证贪心策略

## 🎯 贪心 vs 动态规划

### 何时使用贪心
- **贪心选择性质**: 局部最优选择能导致全局最优
- **无后效性**: 当前选择不影响未来选择
- **最优子结构**: 问题的最优解包含子问题的最优解

### 何时使用DP
- **重叠子问题**: 子问题会重复出现
- **需要考虑所有可能**: 贪心策略无法保证全局最优

## 📊 学习进度
- 完成题目：0 / 18
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **理解贪心本质**: 掌握贪心选择性质和最优子结构
2. **学会排序策略**: 很多贪心问题需要先排序
3. **练习证明**: 学会证明贪心策略的正确性
4. **识别应用场景**: 区分贪心和DP的使用场景
5. **构造反例**: 验证贪心策略是否正确

## 🔧 贪心算法通用模板

### 基础贪心模板
```go
func greedyTemplate(problem []Element) ReturnType {
    // 1. 排序（如果需要）
    sort.Slice(problem, func(i, j int) bool {
        return 排序条件
    })
    
    // 2. 初始化结果
    result := 初始值
    
    // 3. 贪心选择
    for _, element := range problem {
        if 满足贪心条件 {
            // 做出贪心选择
            result = update(result, element)
        }
    }
    
    return result
}
```

### 区间贪心模板
```go
type Interval struct {
    start, end int
}

func intervalGreedy(intervals []Interval) int {
    if len(intervals) == 0 {
        return 0
    }
    
    // 按结束时间排序
    sort.Slice(intervals, func(i, j int) bool {
        return intervals[i].end < intervals[j].end
    })
    
    count := 1
    lastEnd := intervals[0].end
    
    for i := 1; i < len(intervals); i++ {
        if intervals[i].start >= lastEnd {
            count++
            lastEnd = intervals[i].end
        }
    }
    
    return count
}
```

### 多状态贪心模板
```go
func multiStateGreedy(nums []int) int {
    // 维护多个状态
    state1 := 初始状态1
    state2 := 初始状态2
    // ... 更多状态
    
    for _, num := range nums {
        // 基于当前元素更新所有状态
        newState1 := greedyUpdate(state1, state2, num)
        newState2 := greedyUpdate(state1, state2, num)
        
        state1, state2 = newState1, newState2
    }
    
    return 最终状态选择
}
```
