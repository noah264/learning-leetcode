# 分治算法 (Divide & Conquer) - Go语言实现

## 📝 核心概念
- **基本思想**: 将大问题分解为若干个规模较小的相同子问题，递归解决子问题，然后合并结果
- **适用场景**: 问题可以分解为独立的子问题、子问题的解可以合并为原问题的解
- **时间复杂度**: 通常是O(n log n)
- **空间复杂度**: O(log n) ~ O(n)

## 🎯 分治算法特点

### 三个基本步骤
1. **分解 (Divide)**: 将原问题分解为若干个规模较小的子问题
2. **解决 (Conquer)**: 递归地解决各个子问题
3. **合并 (Combine)**: 将子问题的解合并为原问题的解

### 核心思想
- **递归结构**: 问题可以递归地分解
- **独立性**: 子问题之间相互独立
- **最优子结构**: 原问题的最优解包含子问题的最优解

## 🔑 经典分治算法

### 1. **归并排序**
```go
func mergeSort(nums []int) []int {
    if len(nums) <= 1 {
        return nums
    }
    
    // 分解：找到中点
    mid := len(nums) / 2
    
    // 递归解决子问题
    left := mergeSort(nums[:mid])
    right := mergeSort(nums[mid:])
    
    // 合并结果
    return merge(left, right)
}

func merge(left, right []int) []int {
    result := make([]int, 0, len(left)+len(right))
    i, j := 0, 0
    
    // 合并两个有序数组
    for i < len(left) && j < len(right) {
        if left[i] <= right[j] {
            result = append(result, left[i])
            i++
        } else {
            result = append(result, right[j])
            j++
        }
    }
    
    // 添加剩余元素
    result = append(result, left[i:]...)
    result = append(result, right[j:]...)
    
    return result
}
```

### 2. **快速排序**
```go
func quickSort(nums []int, left, right int) {
    if left < right {
        // 分解：找到分区点
        pivot := partition(nums, left, right)
        
        // 递归解决子问题
        quickSort(nums, left, pivot-1)
        quickSort(nums, pivot+1, right)
    }
}

func partition(nums []int, left, right int) int {
    pivot := nums[right]
    i := left - 1
    
    for j := left; j < right; j++ {
        if nums[j] <= pivot {
            i++
            nums[i], nums[j] = nums[j], nums[i]
        }
    }
    
    nums[i+1], nums[right] = nums[right], nums[i+1]
    return i + 1
}
```

### 3. **快速选择**
```go
func quickSelect(nums []int, k int) int {
    return quickSelectHelper(nums, 0, len(nums)-1, k-1)
}

func quickSelectHelper(nums []int, left, right, k int) int {
    if left == right {
        return nums[left]
    }
    
    // 分解：随机选择基准点
    pivotIndex := partition(nums, left, right)
    
    if k == pivotIndex {
        return nums[k]
    } else if k < pivotIndex {
        // 在左半部分查找
        return quickSelectHelper(nums, left, pivotIndex-1, k)
    } else {
        // 在右半部分查找
        return quickSelectHelper(nums, pivotIndex+1, right, k)
    }
}
```

### 4. **最大子数组和 (分治法)**
```go
func maxSubarrayDivideConquer(nums []int) int {
    return maxSubarrayHelper(nums, 0, len(nums)-1)
}

func maxSubarrayHelper(nums []int, left, right int) int {
    if left == right {
        return nums[left]
    }
    
    mid := left + (right-left)/2
    
    // 递归求左半部分的最大子数组和
    leftMax := maxSubarrayHelper(nums, left, mid)
    
    // 递归求右半部分的最大子数组和
    rightMax := maxSubarrayHelper(nums, mid+1, right)
    
    // 求跨越中点的最大子数组和
    crossMax := maxCrossingSubarray(nums, left, mid, right)
    
    return max(max(leftMax, rightMax), crossMax)
}

func maxCrossingSubarray(nums []int, left, mid, right int) int {
    leftSum := math.MinInt32
    sum := 0
    
    // 从中点向左扫描
    for i := mid; i >= left; i-- {
        sum += nums[i]
        if sum > leftSum {
            leftSum = sum
        }
    }
    
    rightSum := math.MinInt32
    sum = 0
    
    // 从中点+1向右扫描
    for i := mid + 1; i <= right; i++ {
        sum += nums[i]
        if sum > rightSum {
            rightSum = sum
        }
    }
    
    return leftSum + rightSum
}
```

### 5. **矩阵乘法 (Strassen算法)**
```go
func matrixMultiply(A, B [][]int) [][]int {
    n := len(A)
    
    // 基本情况
    if n == 1 {
        return [][]int{{A[0][0] * B[0][0]}}
    }
    
    // 分解矩阵
    mid := n / 2
    
    A11 := getSubMatrix(A, 0, 0, mid)
    A12 := getSubMatrix(A, 0, mid, mid)
    A21 := getSubMatrix(A, mid, 0, mid)
    A22 := getSubMatrix(A, mid, mid, mid)
    
    B11 := getSubMatrix(B, 0, 0, mid)
    B12 := getSubMatrix(B, 0, mid, mid)
    B21 := getSubMatrix(B, mid, 0, mid)
    B22 := getSubMatrix(B, mid, mid, mid)
    
    // Strassen的7次乘法
    M1 := matrixMultiply(matrixAdd(A11, A22), matrixAdd(B11, B22))
    M2 := matrixMultiply(matrixAdd(A21, A22), B11)
    M3 := matrixMultiply(A11, matrixSub(B12, B22))
    M4 := matrixMultiply(A22, matrixSub(B21, B11))
    M5 := matrixMultiply(matrixAdd(A11, A12), B22)
    M6 := matrixMultiply(matrixSub(A21, A11), matrixAdd(B11, B12))
    M7 := matrixMultiply(matrixSub(A12, A22), matrixAdd(B21, B22))
    
    // 计算结果子矩阵
    C11 := matrixAdd(matrixSub(matrixAdd(M1, M4), M5), M7)
    C12 := matrixAdd(M3, M5)
    C21 := matrixAdd(M2, M4)
    C22 := matrixAdd(matrixSub(matrixAdd(M1, M3), M2), M6)
    
    // 合并结果
    return combineMatrix(C11, C12, C21, C22)
}

// 辅助函数：矩阵加法
func matrixAdd(A, B [][]int) [][]int {
    n := len(A)
    result := make([][]int, n)
    for i := range result {
        result[i] = make([]int, n)
        for j := range result[i] {
            result[i][j] = A[i][j] + B[i][j]
        }
    }
    return result
}

// 辅助函数：矩阵减法
func matrixSub(A, B [][]int) [][]int {
    n := len(A)
    result := make([][]int, n)
    for i := range result {
        result[i] = make([]int, n)
        for j := range result[i] {
            result[i][j] = A[i][j] - B[i][j]
        }
    }
    return result
}
```

### 6. **大整数乘法 (Karatsuba算法)**
```go
func karatsubaMultiply(x, y string) string {
    // 去掉前导零
    x = strings.TrimLeft(x, "0")
    y = strings.TrimLeft(y, "0")
    
    if x == "" {
        x = "0"
    }
    if y == "" {
        y = "0"
    }
    
    return karatsuba(x, y)
}

func karatsuba(x, y string) string {
    // 基本情况
    if len(x) == 1 || len(y) == 1 {
        return basicMultiply(x, y)
    }
    
    // 确保长度相等
    maxLen := max(len(x), len(y))
    if maxLen%2 == 1 {
        maxLen++
    }
    
    x = padLeft(x, maxLen)
    y = padLeft(y, maxLen)
    
    // 分解
    mid := maxLen / 2
    x1 := x[:len(x)-mid]
    x0 := x[len(x)-mid:]
    y1 := y[:len(y)-mid]
    y0 := y[len(y)-mid:]
    
    // 递归计算
    z2 := karatsuba(x1, y1)
    z0 := karatsuba(x0, y0)
    
    x1_plus_x0 := addStrings(x1, x0)
    y1_plus_y0 := addStrings(y1, y0)
    z1_temp := karatsuba(x1_plus_x0, y1_plus_y0)
    z1 := subtractStrings(subtractStrings(z1_temp, z2), z0)
    
    // 合并结果
    result := addStrings(addStrings(shiftLeft(z2, 2*mid), shiftLeft(z1, mid)), z0)
    
    return strings.TrimLeft(result, "0")
}

// 辅助函数实现...
func basicMultiply(x, y string) string {
    xi, _ := strconv.Atoi(x)
    yi, _ := strconv.Atoi(y)
    return strconv.Itoa(xi * yi)
}

func addStrings(num1, num2 string) string {
    i, j := len(num1)-1, len(num2)-1
    carry := 0
    result := ""
    
    for i >= 0 || j >= 0 || carry > 0 {
        sum := carry
        if i >= 0 {
            sum += int(num1[i] - '0')
            i--
        }
        if j >= 0 {
            sum += int(num2[j] - '0')
            j--
        }
        
        result = strconv.Itoa(sum%10) + result
        carry = sum / 10
    }
    
    return result
}
```

### 7. **最近点对问题**
```go
type Point struct {
    X, Y float64
}

func closestPairDistance(points []Point) float64 {
    if len(points) < 2 {
        return math.Inf(1)
    }
    
    // 预处理：按x坐标排序
    pointsByX := make([]Point, len(points))
    copy(pointsByX, points)
    sort.Slice(pointsByX, func(i, j int) bool {
        return pointsByX[i].X < pointsByX[j].X
    })
    
    return closestPairRec(pointsByX)
}

func closestPairRec(pointsByX []Point) float64 {
    n := len(pointsByX)
    
    // 基本情况：使用暴力法
    if n <= 3 {
        return bruteForceClosest(pointsByX)
    }
    
    // 分解
    mid := n / 2
    midPoint := pointsByX[mid]
    
    left := pointsByX[:mid]
    right := pointsByX[mid:]
    
    // 递归求解
    dl := closestPairRec(left)
    dr := closestPairRec(right)
    
    minDist := math.Min(dl, dr)
    
    // 检查跨越分割线的点对
    strip := []Point{}
    for _, p := range pointsByX {
        if math.Abs(p.X-midPoint.X) < minDist {
            strip = append(strip, p)
        }
    }
    
    // 按y坐标排序
    sort.Slice(strip, func(i, j int) bool {
        return strip[i].Y < strip[j].Y
    })
    
    // 检查strip中的最近点对
    stripDist := stripClosest(strip, minDist)
    
    return math.Min(minDist, stripDist)
}

func bruteForceClosest(points []Point) float64 {
    minDist := math.Inf(1)
    
    for i := 0; i < len(points); i++ {
        for j := i + 1; j < len(points); j++ {
            dist := distance(points[i], points[j])
            if dist < minDist {
                minDist = dist
            }
        }
    }
    
    return minDist
}

func stripClosest(strip []Point, d float64) float64 {
    minDist := d
    
    for i := 0; i < len(strip); i++ {
        j := i + 1
        for j < len(strip) && (strip[j].Y-strip[i].Y) < minDist {
            dist := distance(strip[i], strip[j])
            if dist < minDist {
                minDist = dist
            }
            j++
        }
    }
    
    return minDist
}

func distance(p1, p2 Point) float64 {
    dx := p1.X - p2.X
    dy := p1.Y - p2.Y
    return math.Sqrt(dx*dx + dy*dy)
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [169. 多数元素](https://leetcode.cn/problems/majority-element/) - 分治基础
- [ ] [108. 将有序数组转换为二叉搜索树](https://leetcode.cn/problems/convert-sorted-array-to-binary-search-tree/) - 树的分治

### 进阶级 (Medium)  
- [ ] [53. 最大子数组和](https://leetcode.cn/problems/maximum-subarray/) - 经典分治
- [ ] [215. 数组中的第K个最大元素](https://leetcode.cn/problems/kth-largest-element-in-an-array/) - 快速选择
- [ ] [241. 为运算表达式设计优先级](https://leetcode.cn/problems/different-ways-to-add-parentheses/) - 表达式分治
- [ ] [395. 至少有 K 个重复字符的最长子串](https://leetcode.cn/problems/longest-substring-with-at-least-k-repeating-characters/) - 字符串分治

### 挑战级 (Hard)
- [ ] [23. 合并K个升序链表](https://leetcode.cn/problems/merge-k-sorted-lists/) - 链表分治
- [ ] [312. 戳气球](https://leetcode.cn/problems/burst-balloons/) - 复杂分治DP
- [ ] [493. 翻转对](https://leetcode.cn/problems/reverse-pairs/) - 归并排序变种

## 💡 分治算法优化技巧

### 1. **主定理分析**
对于递归关系 T(n) = aT(n/b) + f(n)：
- 如果 f(n) = O(n^(log_b(a) - ε))，则 T(n) = Θ(n^log_b(a))
- 如果 f(n) = Θ(n^log_b(a))，则 T(n) = Θ(n^log_b(a) * log n)  
- 如果 f(n) = Ω(n^(log_b(a) + ε))，则 T(n) = Θ(f(n))

### 2. **缓存友好的分治**
```go
func cacheEfficientDivideConquer(arr []int, left, right int) {
    if right - left < THRESHOLD {
        // 使用简单算法处理小规模问题
        simpleAlgorithm(arr, left, right)
        return
    }
    
    mid := left + (right - left) / 2
    cacheEfficientDivideConquer(arr, left, mid)
    cacheEfficientDivideConquer(arr, mid + 1, right)
    
    // 合并操作
    combine(arr, left, mid, right)
}
```

## ⚠️ 常见陷阱
- **递归深度**: 可能导致栈溢出，需要考虑迭代实现
- **基本情况**: 边界条件处理不当
- **数据划分**: 划分不均匀导致退化
- **合并复杂度**: 合并步骤的时间复杂度影响整体效率
- **内存使用**: 递归调用的空间开销

## 📊 学习进度
- 完成题目：0 / 8
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **理解三步骤**: 分解-解决-合并的思维模式
2. **掌握经典算法**: 归并排序、快速排序等基础算法
3. **学会复杂度分析**: 使用主定理分析时间复杂度
4. **注意实现细节**: 边界条件和递归终止条件
5. **练习优化技巧**: 迭代实现、缓存优化等

## 🔧 分治算法通用模板

### 基础分治模板
```go
func divideConquer(problem ProblemType, left, right int) ResultType {
    // 基本情况
    if left >= right || shouldUseBaseCase(problem, left, right) {
        return baseCaseSolution(problem, left, right)
    }
    
    // 分解问题
    mid := left + (right - left) / 2
    
    // 递归解决子问题
    leftResult := divideConquer(problem, left, mid)
    rightResult := divideConquer(problem, mid + 1, right)
    
    // 合并结果
    return combine(leftResult, rightResult, problem, left, mid, right)
}
```

### 数组分治模板
```go
func arrayDivideConquer(arr []int) ResultType {
    return arrayDCHelper(arr, 0, len(arr) - 1)
}

func arrayDCHelper(arr []int, left, right int) ResultType {
    // 基本情况
    if left == right {
        return process(arr[left])
    }
    
    if left > right {
        return defaultValue
    }
    
    // 分解
    mid := left + (right - left) / 2
    
    // 递归
    leftResult := arrayDCHelper(arr, left, mid)
    rightResult := arrayDCHelper(arr, mid + 1, right)
    
    // 合并
    return mergeResults(leftResult, rightResult, arr, left, mid, right)
}
```

### 优化的分治模板
```go
func optimizedDivideConquer(problem ProblemType) ResultType {
    // 预处理
    preprocessed := preprocess(problem)
    
    return optimizedDCHelper(preprocessed, 0, len(preprocessed) - 1)
}

func optimizedDCHelper(problem ProblemType, left, right int) ResultType {
    // 小规模问题使用简单算法
    if right - left < THRESHOLD {
        return bruteForce(problem, left, right)
    }
    
    // 分解
    mid := left + (right - left) / 2
    
    // 并行递归（如果可能）
    leftResult := optimizedDCHelper(problem, left, mid)
    rightResult := optimizedDCHelper(problem, mid + 1, right)
    
    // 高效合并
    return efficientCombine(leftResult, rightResult, problem, left, mid, right)
}
```
