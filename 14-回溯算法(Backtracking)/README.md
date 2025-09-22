# 回溯算法 (Backtracking) - Go语言实现

## 📝 核心概念
- **基本思想**: 系统地搜索问题的所有可能解，通过"试探-回退"的方式找到满足条件的解
- **适用场景**: 组合问题、排列问题、子集问题、棋盘问题、路径问题
- **时间复杂度**: 通常是指数级 O(2^n) 或 O(n!)
- **空间复杂度**: O(递归深度)

## 🎯 回溯算法特点

### 核心思想
1. **选择**: 在每一步选择一个可能的选项
2. **约束**: 检查当前选择是否满足约束条件
3. **目标**: 检查是否达到目标状态
4. **回退**: 如果当前路径无法找到解，则回退到上一步

### 解题框架
```go
func backtrack(选择列表, 路径) {
    if 满足结束条件 {
        result = append(result, 路径的副本)
        return
    }
    
    for 选择 in 选择列表 {
        做选择
        backtrack(选择列表, 路径)
        撤销选择
    }
}
```

## 🔑 经典回溯问题

### 1. **全排列问题**

#### 无重复元素的全排列
```go
func permute(nums []int) [][]int {
    var result [][]int
    var path []int
    used := make([]bool, len(nums))
    
    var backtrack func()
    backtrack = func() {
        // 结束条件
        if len(path) == len(nums) {
            // 必须创建副本
            temp := make([]int, len(path))
            copy(temp, path)
            result = append(result, temp)
            return
        }
        
        // 选择
        for i, num := range nums {
            if used[i] {
                continue
            }
            
            // 做选择
            path = append(path, num)
            used[i] = true
            
            backtrack()
            
            // 撤销选择
            path = path[:len(path)-1]
            used[i] = false
        }
    }
    
    backtrack()
    return result
}
```

#### 有重复元素的全排列
```go
func permuteUnique(nums []int) [][]int {
    var result [][]int
    var path []int
    used := make([]bool, len(nums))
    
    // 排序以便跳过重复元素
    sort.Ints(nums)
    
    var backtrack func()
    backtrack = func() {
        if len(path) == len(nums) {
            temp := make([]int, len(path))
            copy(temp, path)
            result = append(result, temp)
            return
        }
        
        for i := 0; i < len(nums); i++ {
            if used[i] {
                continue
            }
            
            // 跳过重复元素
            if i > 0 && nums[i] == nums[i-1] && !used[i-1] {
                continue
            }
            
            path = append(path, nums[i])
            used[i] = true
            
            backtrack()
            
            path = path[:len(path)-1]
            used[i] = false
        }
    }
    
    backtrack()
    return result
}
```

### 2. **组合问题**

#### 基本组合
```go
func combine(n int, k int) [][]int {
    var result [][]int
    var path []int
    
    var backtrack func(int)
    backtrack = func(start int) {
        // 结束条件
        if len(path) == k {
            temp := make([]int, len(path))
            copy(temp, path)
            result = append(result, temp)
            return
        }
        
        // 剪枝：剩余数量不够
        for i := start; i <= n-(k-len(path))+1; i++ {
            path = append(path, i)
            backtrack(i + 1)
            path = path[:len(path)-1]
        }
    }
    
    backtrack(1)
    return result
}
```

#### 组合总和
```go
func combinationSum(candidates []int, target int) [][]int {
    var result [][]int
    var path []int
    
    var backtrack func(int, int)
    backtrack = func(start, remain int) {
        if remain == 0 {
            temp := make([]int, len(path))
            copy(temp, path)
            result = append(result, temp)
            return
        }
        
        for i := start; i < len(candidates); i++ {
            if candidates[i] > remain {
                continue
            }
            
            path = append(path, candidates[i])
            // 可以重复使用，所以传递i而不是i+1
            backtrack(i, remain-candidates[i])
            path = path[:len(path)-1]
        }
    }
    
    backtrack(0, target)
    return result
}
```

### 3. **子集问题**

#### 基本子集
```go
func subsets(nums []int) [][]int {
    var result [][]int
    var path []int
    
    var backtrack func(int)
    backtrack = func(start int) {
        // 每个节点都是一个子集
        temp := make([]int, len(path))
        copy(temp, path)
        result = append(result, temp)
        
        for i := start; i < len(nums); i++ {
            path = append(path, nums[i])
            backtrack(i + 1)
            path = path[:len(path)-1]
        }
    }
    
    backtrack(0)
    return result
}
```

#### 有重复元素的子集
```go
func subsetsWithDup(nums []int) [][]int {
    var result [][]int
    var path []int
    
    sort.Ints(nums) // 排序以便跳过重复
    
    var backtrack func(int)
    backtrack = func(start int) {
        temp := make([]int, len(path))
        copy(temp, path)
        result = append(result, temp)
        
        for i := start; i < len(nums); i++ {
            // 跳过重复元素
            if i > start && nums[i] == nums[i-1] {
                continue
            }
            
            path = append(path, nums[i])
            backtrack(i + 1)
            path = path[:len(path)-1]
        }
    }
    
    backtrack(0)
    return result
}
```

### 4. **N皇后问题**
```go
func solveNQueens(n int) [][]string {
    var result [][]string
    board := make([]string, n)
    for i := range board {
        board[i] = strings.Repeat(".", n)
    }
    
    var backtrack func(int)
    backtrack = func(row int) {
        if row == n {
            // 找到一个解
            temp := make([]string, n)
            copy(temp, board)
            result = append(result, temp)
            return
        }
        
        for col := 0; col < n; col++ {
            if !isValid(board, row, col) {
                continue
            }
            
            // 做选择
            setQueen(board, row, col)
            backtrack(row + 1)
            // 撤销选择
            removeQueen(board, row, col)
        }
    }
    
    backtrack(0)
    return result
}

func isValid(board []string, row, col int) bool {
    n := len(board)
    
    // 检查列
    for i := 0; i < row; i++ {
        if board[i][col] == 'Q' {
            return false
        }
    }
    
    // 检查左上对角线
    for i, j := row-1, col-1; i >= 0 && j >= 0; i, j = i-1, j-1 {
        if board[i][j] == 'Q' {
            return false
        }
    }
    
    // 检查右上对角线
    for i, j := row-1, col+1; i >= 0 && j < n; i, j = i-1, j+1 {
        if board[i][j] == 'Q' {
            return false
        }
    }
    
    return true
}

func setQueen(board []string, row, col int) {
    chars := []rune(board[row])
    chars[col] = 'Q'
    board[row] = string(chars)
}

func removeQueen(board []string, row, col int) {
    chars := []rune(board[row])
    chars[col] = '.'
    board[row] = string(chars)
}
```

### 5. **数独求解**
```go
func solveSudoku(board [][]byte) {
    var backtrack func() bool
    backtrack = func() bool {
        for i := 0; i < 9; i++ {
            for j := 0; j < 9; j++ {
                if board[i][j] == '.' {
                    for c := '1'; c <= '9'; c++ {
                        if isValidSudoku(board, i, j, byte(c)) {
                            board[i][j] = byte(c)
                            
                            if backtrack() {
                                return true
                            }
                            
                            board[i][j] = '.'
                        }
                    }
                    return false
                }
            }
        }
        return true
    }
    
    backtrack()
}

func isValidSudoku(board [][]byte, row, col int, c byte) bool {
    for i := 0; i < 9; i++ {
        // 检查行
        if board[row][i] == c {
            return false
        }
        // 检查列
        if board[i][col] == c {
            return false
        }
        // 检查3x3方格
        if board[3*(row/3)+i/3][3*(col/3)+i%3] == c {
            return false
        }
    }
    return true
}
```

### 6. **单词搜索**
```go
func exist(board [][]byte, word string) bool {
    if len(board) == 0 || len(word) == 0 {
        return false
    }
    
    rows, cols := len(board), len(board[0])
    visited := make([][]bool, rows)
    for i := range visited {
        visited[i] = make([]bool, cols)
    }
    
    var backtrack func(int, int, int) bool
    backtrack = func(row, col, index int) bool {
        if index == len(word) {
            return true
        }
        
        if row < 0 || row >= rows || col < 0 || col >= cols ||
           visited[row][col] || board[row][col] != word[index] {
            return false
        }
        
        visited[row][col] = true
        
        // 四个方向搜索
        directions := [][]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}
        for _, dir := range directions {
            newRow, newCol := row+dir[0], col+dir[1]
            if backtrack(newRow, newCol, index+1) {
                visited[row][col] = false
                return true
            }
        }
        
        visited[row][col] = false
        return false
    }
    
    // 从每个位置开始搜索
    for i := 0; i < rows; i++ {
        for j := 0; j < cols; j++ {
            if backtrack(i, j, 0) {
                return true
            }
        }
    }
    
    return false
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [17. 电话号码的字母组合](https://leetcode.cn/problems/letter-combinations-of-a-phone-number/) - 基础回溯

### 进阶级 (Medium)
- [ ] [22. 括号生成](https://leetcode.cn/problems/generate-parentheses/) - 回溯+剪枝
- [ ] [39. 组合总和](https://leetcode.cn/problems/combination-sum/) - 组合问题
- [ ] [40. 组合总和 II](https://leetcode.cn/problems/combination-sum-ii/) - 去重组合
- [ ] [46. 全排列](https://leetcode.cn/problems/permutations/) - 排列经典
- [ ] [47. 全排列 II](https://leetcode.cn/problems/permutations-ii/) - 去重排列
- [ ] [77. 组合](https://leetcode.cn/problems/combinations/) - 基础组合
- [ ] [78. 子集](https://leetcode.cn/problems/subsets/) - 子集经典
- [ ] [79. 单词搜索](https://leetcode.cn/problems/word-search/) - 二维回溯
- [ ] [90. 子集 II](https://leetcode.cn/problems/subsets-ii/) - 去重子集
- [ ] [93. 复原 IP 地址](https://leetcode.cn/problems/restore-ip-addresses/) - 字符串回溯
- [ ] [131. 分割回文串](https://leetcode.cn/problems/palindrome-partitioning/) - 字符串分割

### 挑战级 (Hard)
- [ ] [37. 解数独](https://leetcode.cn/problems/sudoku-solver/) - 约束满足问题
- [ ] [51. N 皇后](https://leetcode.cn/problems/n-queens/) - 经典回溯
- [ ] [52. N皇后 II](https://leetcode.cn/problems/n-queens-ii/) - N皇后变种
- [ ] [212. 单词搜索 II](https://leetcode.cn/problems/word-search-ii/) - Trie+回溯

## 💡 回溯优化技巧

### 1. **剪枝优化**
```go
// 在组合问题中的剪枝
func combineWithPruning(n int, k int) [][]int {
    var result [][]int
    var path []int
    
    var backtrack func(int)
    backtrack = func(start int) {
        // 剪枝：剩余元素不够
        if len(path) + (n - start + 1) < k {
            return
        }
        
        if len(path) == k {
            temp := make([]int, len(path))
            copy(temp, path)
            result = append(result, temp)
            return
        }
        
        for i := start; i <= n; i++ {
            path = append(path, i)
            backtrack(i + 1)
            path = path[:len(path)-1]
        }
    }
    
    backtrack(1)
    return result
}
```

### 2. **位运算优化**
```go
// N皇后问题的位运算优化
func totalNQueens(n int) int {
    count := 0
    
    var backtrack func(int, int, int, int)
    backtrack = func(row, cols, diag1, diag2 int) {
        if row == n {
            count++
            return
        }
        
        // 可以放置皇后的位置
        availablePos := ((1 << n) - 1) & (^(cols | diag1 | diag2))
        
        for availablePos != 0 {
            // 取最右边的1
            pos := availablePos & (-availablePos)
            availablePos &= availablePos - 1
            
            backtrack(row+1, cols|pos, (diag1|pos)<<1, (diag2|pos)>>1)
        }
    }
    
    backtrack(0, 0, 0, 0)
    return count
}
```

## ⚠️ 常见陷阱
- **路径复制**: 添加到结果时必须创建路径的副本
- **状态恢复**: 回退时必须完全恢复之前的状态
- **重复处理**: 有重复元素时需要排序和跳过
- **剪枝时机**: 及早剪枝提高效率
- **边界检查**: 数组越界和递归终止条件

## 📊 学习进度
- 完成题目：0 / 17
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **掌握基本框架**: 选择-约束-目标-回退的思维模式
2. **理解状态空间**: 画出状态空间树帮助理解
3. **熟练剪枝**: 学会在合适时机进行剪枝优化
4. **注意去重**: 处理有重复元素的情况
5. **练习复杂约束**: 如N皇后、数独等约束满足问题

## 🔧 回溯算法通用模板

### 基础模板
```go
func backtrackTemplate(problem interface{}) []interface{} {
    var result []interface{}
    var path []interface{}
    
    var backtrack func(选择列表)
    backtrack = func(choices interface{}) {
        // 结束条件
        if 满足结束条件 {
            // 必须创建副本
            temp := make([]interface{}, len(path))
            copy(temp, path)
            result = append(result, temp)
            return
        }
        
        // 遍历所有选择
        for _, choice := range choices {
            if !满足约束条件 {
                continue // 剪枝
            }
            
            // 做选择
            path = append(path, choice)
            // 更新选择列表
            newChoices := 更新后的选择列表
            
            backtrack(newChoices)
            
            // 撤销选择
            path = path[:len(path)-1]
        }
    }
    
    backtrack(初始选择列表)
    return result
}
```

### 二维网格回溯模板
```go
func gridBacktrack(board [][]interface{}, target interface{}) bool {
    rows, cols := len(board), len(board[0])
    visited := make([][]bool, rows)
    for i := range visited {
        visited[i] = make([]bool, cols)
    }
    
    var backtrack func(int, int, 其他参数) bool
    backtrack = func(row, col int, 其他参数) bool {
        // 边界检查
        if row < 0 || row >= rows || col < 0 || col >= cols {
            return false
        }
        
        // 访问检查
        if visited[row][col] {
            return false
        }
        
        // 约束检查
        if !满足约束条件 {
            return false
        }
        
        // 目标检查
        if 满足目标条件 {
            return true
        }
        
        // 标记访问
        visited[row][col] = true
        
        // 四个方向或八个方向搜索
        directions := [][]int{{0,1}, {1,0}, {0,-1}, {-1,0}}
        for _, dir := range directions {
            newRow, newCol := row + dir[0], col + dir[1]
            if backtrack(newRow, newCol, 更新的参数) {
                visited[row][col] = false
                return true
            }
        }
        
        // 撤销访问标记
        visited[row][col] = false
        return false
    }
    
    // 从所有可能的起点开始
    for i := 0; i < rows; i++ {
        for j := 0; j < cols; j++ {
            if backtrack(i, j, 初始参数) {
                return true
            }
        }
    }
    
    return false
}
```
