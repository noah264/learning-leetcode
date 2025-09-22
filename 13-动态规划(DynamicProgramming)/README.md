# 动态规划 (Dynamic Programming) - Go语言实现

## 📝 核心概念
- **基本思想**: 将复杂问题分解为重叠子问题，通过存储子问题的解避免重复计算
- **适用场景**: 最优化问题、计数问题、存在重叠子问题和最优子结构
- **时间复杂度**: 通常从指数级优化到多项式级
- **空间复杂度**: O(n) ~ O(n²)

## 🎯 DP核心要素

### 1. **重叠子问题**
- 递归过程中相同子问题被多次求解
- 通过记忆化避免重复计算

### 2. **最优子结构**
- 问题的最优解包含子问题的最优解
- 可以从子问题的最优解构造原问题的最优解

### 3. **状态转移方程**
- 描述状态之间的关系
- dp[i] = f(dp[i-1], dp[i-2], ...)

## 🔑 DP解题步骤

### 标准流程
1. **定义状态**: dp[i]表示什么
2. **确定边界**: 初始状态的值
3. **推导状态转移方程**: 状态间的递推关系
4. **确定计算顺序**: 自底向上还是自顶向下
5. **优化空间复杂度**: 滚动数组等技巧

## 🔑 经典DP问题类型

### 1. **线性DP**

#### 爬楼梯问题
```go
func climbStairs(n int) int {
    if n <= 2 {
        return n
    }
    
    dp := make([]int, n+1)
    dp[1], dp[2] = 1, 2
    
    for i := 3; i <= n; i++ {
        dp[i] = dp[i-1] + dp[i-2]
    }
    
    return dp[n]
}

// 空间优化版本
func climbStairsOptimized(n int) int {
    if n <= 2 {
        return n
    }
    
    prev2, prev1 := 1, 2
    for i := 3; i <= n; i++ {
        current := prev1 + prev2
        prev2, prev1 = prev1, current
    }
    
    return prev1
}
```

#### 打家劫舍问题
```go
func rob(nums []int) int {
    if len(nums) == 0 {
        return 0
    }
    if len(nums) == 1 {
        return nums[0]
    }
    
    n := len(nums)
    dp := make([]int, n)
    dp[0] = nums[0]
    dp[1] = max(nums[0], nums[1])
    
    for i := 2; i < n; i++ {
        dp[i] = max(dp[i-1], dp[i-2]+nums[i])
    }
    
    return dp[n-1]
}

// 空间优化版本
func robOptimized(nums []int) int {
    if len(nums) == 0 {
        return 0
    }
    if len(nums) == 1 {
        return nums[0]
    }
    
    prev2, prev1 := nums[0], max(nums[0], nums[1])
    
    for i := 2; i < len(nums); i++ {
        current := max(prev1, prev2+nums[i])
        prev2, prev1 = prev1, current
    }
    
    return prev1
}
```

### 2. **背包DP**

#### 0-1背包问题
```go
func knapsack01(weights []int, values []int, capacity int) int {
    n := len(weights)
    // dp[i][w]表示前i个物品在容量w下的最大价值
    dp := make([][]int, n+1)
    for i := range dp {
        dp[i] = make([]int, capacity+1)
    }
    
    for i := 1; i <= n; i++ {
        for w := 0; w <= capacity; w++ {
            // 不选择第i个物品
            dp[i][w] = dp[i-1][w]
            
            // 如果能选择第i个物品
            if w >= weights[i-1] {
                dp[i][w] = max(dp[i][w], dp[i-1][w-weights[i-1]]+values[i-1])
            }
        }
    }
    
    return dp[n][capacity]
}

// 空间优化版本
func knapsack01Optimized(weights []int, values []int, capacity int) int {
    dp := make([]int, capacity+1)
    
    for i := 0; i < len(weights); i++ {
        // 逆序遍历，避免重复使用
        for w := capacity; w >= weights[i]; w-- {
            dp[w] = max(dp[w], dp[w-weights[i]]+values[i])
        }
    }
    
    return dp[capacity]
}
```

#### 完全背包问题
```go
func knapsackComplete(weights []int, values []int, capacity int) int {
    dp := make([]int, capacity+1)
    
    for i := 0; i < len(weights); i++ {
        // 正序遍历，允许重复使用
        for w := weights[i]; w <= capacity; w++ {
            dp[w] = max(dp[w], dp[w-weights[i]]+values[i])
        }
    }
    
    return dp[capacity]
}
```

### 3. **区间DP**

#### 最长回文子序列
```go
func longestPalindromeSubseq(s string) int {
    n := len(s)
    // dp[i][j]表示s[i:j+1]中最长回文子序列的长度
    dp := make([][]int, n)
    for i := range dp {
        dp[i] = make([]int, n)
    }
    
    // 单个字符的回文长度为1
    for i := 0; i < n; i++ {
        dp[i][i] = 1
    }
    
    // 按区间长度递增
    for length := 2; length <= n; length++ {
        for i := 0; i <= n-length; i++ {
            j := i + length - 1
            if s[i] == s[j] {
                dp[i][j] = dp[i+1][j-1] + 2
            } else {
                dp[i][j] = max(dp[i+1][j], dp[i][j-1])
            }
        }
    }
    
    return dp[0][n-1]
}
```

### 4. **树形DP**

#### 二叉树中的最大路径和
```go
func maxPathSum(root *TreeNode) int {
    maxSum := math.MinInt32
    
    var dfs func(*TreeNode) int
    dfs = func(node *TreeNode) int {
        if node == nil {
            return 0
        }
        
        // 左右子树贡献的最大路径和（负数不选择）
        leftGain := max(dfs(node.Left), 0)
        rightGain := max(dfs(node.Right), 0)
        
        // 当前节点为根的最大路径和
        currentMax := node.Val + leftGain + rightGain
        maxSum = max(maxSum, currentMax)
        
        // 返回当前节点能向上贡献的最大路径和
        return node.Val + max(leftGain, rightGain)
    }
    
    dfs(root)
    return maxSum
}
```

### 5. **状态机DP**

#### 买卖股票的最佳时机
```go
func maxProfit(prices []int) int {
    if len(prices) <= 1 {
        return 0
    }
    
    n := len(prices)
    // dp[i][0] = 第i天不持有股票的最大利润
    // dp[i][1] = 第i天持有股票的最大利润
    dp := make([][2]int, n)
    
    dp[0][0] = 0
    dp[0][1] = -prices[0]
    
    for i := 1; i < n; i++ {
        dp[i][0] = max(dp[i-1][0], dp[i-1][1]+prices[i])
        dp[i][1] = max(dp[i-1][1], -prices[i]) // 只能买入一次
    }
    
    return dp[n-1][0]
}

// 可以多次买卖
func maxProfitMultiple(prices []int) int {
    if len(prices) <= 1 {
        return 0
    }
    
    hold := -prices[0]    // 持有股票
    notHold := 0          // 不持有股票
    
    for i := 1; i < len(prices); i++ {
        newHold := max(hold, notHold-prices[i])
        newNotHold := max(notHold, hold+prices[i])
        hold, notHold = newHold, newNotHold
    }
    
    return notHold
}
```

### 6. **数位DP**

#### 数字1的个数
```go
func countDigitOne(n int) int {
    if n <= 0 {
        return 0
    }
    
    count := 0
    factor := 1
    
    for n/factor > 0 {
        lower := n - (n/factor)*factor
        current := (n / factor) % 10
        higher := n / (factor * 10)
        
        if current == 0 {
            count += higher * factor
        } else if current == 1 {
            count += higher*factor + lower + 1
        } else {
            count += (higher + 1) * factor
        }
        
        factor *= 10
    }
    
    return count
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [70. 爬楼梯](https://leetcode.cn/problems/climbing-stairs/) - DP入门经典
- [ ] [121. 买卖股票的最佳时机](https://leetcode.cn/problems/best-time-to-buy-and-sell-stock/) - 简单状态机
- [ ] [198. 打家劫舍](https://leetcode.cn/problems/house-robber/) - 线性DP
- [ ] [746. 使用最小花费爬楼梯](https://leetcode.cn/problems/min-cost-climbing-stairs/) - 爬楼梯变种

### 进阶级 (Medium)
- [ ] [5. 最长回文子串](https://leetcode.cn/problems/longest-palindromic-substring/) - 区间DP
- [ ] [22. 括号生成](https://leetcode.cn/problems/generate-parentheses/) - 状态DP
- [ ] [53. 最大子数组和](https://leetcode.cn/problems/maximum-subarray/) - Kadane算法
- [ ] [62. 不同路径](https://leetcode.cn/problems/unique-paths/) - 路径计数DP
- [ ] [63. 不同路径 II](https://leetcode.cn/problems/unique-paths-ii/) - 有障碍的路径计数
- [ ] [64. 最小路径和](https://leetcode.cn/problems/minimum-path-sum/) - 路径最值DP
- [ ] [91. 解码方法](https://leetcode.cn/problems/decode-ways/) - 字符串DP
- [ ] [96. 不同的二叉搜索树](https://leetcode.cn/problems/unique-binary-search-trees/) - 卡特兰数
- [ ] [120. 三角形最小路径和](https://leetcode.cn/problems/triangle/) - 路径DP
- [ ] [139. 单词拆分](https://leetcode.cn/problems/word-break/) - 字符串DP
- [ ] [152. 乘积最大子数组](https://leetcode.cn/problems/maximum-product-subarray/) - 状态DP
- [ ] [213. 打家劫舍 II](https://leetcode.cn/problems/house-robber-ii/) - 环形DP
- [ ] [221. 最大正方形](https://leetcode.cn/problems/maximal-square/) - 二维DP
- [ ] [279. 完全平方数](https://leetcode.cn/problems/perfect-squares/) - 完全背包
- [ ] [300. 最长递增子序列](https://leetcode.cn/problems/longest-increasing-subsequence/) - LIS经典
- [ ] [322. 零钱兑换](https://leetcode.cn/problems/coin-change/) - 完全背包
- [ ] [343. 整数拆分](https://leetcode.cn/problems/integer-break/) - 数学DP
- [ ] [416. 分割等和子集](https://leetcode.cn/problems/partition-equal-subset-sum/) - 0-1背包
- [ ] [494. 目标和](https://leetcode.cn/problems/target-sum/) - 01背包变种
- [ ] [516. 最长回文子序列](https://leetcode.cn/problems/longest-palindromic-subsequence/) - 区间DP
- [ ] [518. 零钱兑换 II](https://leetcode.cn/problems/coin-change-2/) - 完全背包计数

### 挑战级 (Hard)
- [ ] [10. 正则表达式匹配](https://leetcode.cn/problems/regular-expression-matching/) - 字符串匹配DP
- [ ] [32. 最长有效括号](https://leetcode.cn/problems/longest-valid-parentheses/) - 复杂状态DP
- [ ] [72. 编辑距离](https://leetcode.cn/problems/edit-distance/) - 字符串编辑DP
- [ ] [85. 最大矩形](https://leetcode.cn/problems/maximal-rectangle/) - 二维DP
- [ ] [87. 扰乱字符串](https://leetcode.cn/problems/scramble-string/) - 区间DP
- [ ] [115. 不同的子序列](https://leetcode.cn/problems/distinct-subsequences/) - 字符串DP
- [ ] [123. 买卖股票的最佳时机 III](https://leetcode.cn/problems/best-time-to-buy-and-sell-stock-iii/) - 状态机DP
- [ ] [188. 买卖股票的最佳时机 IV](https://leetcode.cn/problems/best-time-to-buy-and-sell-stock-iv/) - 复杂状态机
- [ ] [312. 戳气球](https://leetcode.cn/problems/burst-balloons/) - 区间DP
- [ ] [887. 鸡蛋掉落](https://leetcode.cn/problems/super-egg-drop/) - 复杂DP

## 💡 DP优化技巧

### 1. **空间优化**
```go
// 滚动数组优化
func longestCommonSubsequence(text1, text2 string) int {
    m, n := len(text1), len(text2)
    if m < n {
        text1, text2 = text2, text1
        m, n = n, m
    }
    
    prev := make([]int, n+1)
    curr := make([]int, n+1)
    
    for i := 1; i <= m; i++ {
        for j := 1; j <= n; j++ {
            if text1[i-1] == text2[j-1] {
                curr[j] = prev[j-1] + 1
            } else {
                curr[j] = max(curr[j-1], prev[j])
            }
        }
        prev, curr = curr, prev
    }
    
    return prev[n]
}
```

### 2. **记忆化搜索**
```go
func coinChange(coins []int, amount int) int {
    memo := make(map[int]int)
    
    var dp func(int) int
    dp = func(n int) int {
        if n == 0 {
            return 0
        }
        if n < 0 {
            return -1
        }
        
        if val, exists := memo[n]; exists {
            return val
        }
        
        result := math.MaxInt32
        for _, coin := range coins {
            sub := dp(n - coin)
            if sub != -1 {
                result = min(result, sub+1)
            }
        }
        
        if result == math.MaxInt32 {
            memo[n] = -1
        } else {
            memo[n] = result
        }
        
        return memo[n]
    }
    
    return dp(amount)
}
```

## ⚠️ 常见陷阱
- **状态定义**: 状态定义不清晰或不完整
- **边界条件**: 初始状态设置错误
- **状态转移**: 转移方程推导错误
- **计算顺序**: 依赖关系处理不当
- **空间优化**: 优化时破坏了依赖关系

## 📊 学习进度
- 完成题目：0 / 35
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **掌握基本思想**: 理解重叠子问题和最优子结构
2. **熟练状态定义**: 这是DP的关键步骤
3. **多练习类型**: 线性、背包、区间、树形、状态机等
4. **注意优化**: 空间优化和时间优化技巧
5. **建立模板**: 总结常见问题的解题模板

## 🔧 DP通用解题模板

### 自顶向下（记忆化搜索）
```go
func dpTopDown(problem interface{}) int {
    memo := make(map[string]int)
    
    var dp func(state interface{}) int
    dp = func(state interface{}) int {
        // 边界条件
        if /* base case */ {
            return /* base value */
        }
        
        // 检查备忘录
        key := /* state to string */
        if val, exists := memo[key]; exists {
            return val
        }
        
        // 状态转移
        result := /* initial value */
        for /* all choices */ {
            result = /* optimal of (result, dp(next_state)) */
        }
        
        memo[key] = result
        return result
    }
    
    return dp(/* initial state */)
}
```

### 自底向上（迭代）
```go
func dpBottomUp(problem interface{}) int {
    // 创建DP表
    dp := make([]int, /* size */)
    
    // 初始化边界条件
    dp[0] = /* base value */
    
    // 填表
    for i := 1; i < len(dp); i++ {
        for /* all choices */ {
            dp[i] = /* optimal of (dp[i], dp[prev] + cost) */
        }
    }
    
    return dp[len(dp)-1]
}
```
