# 排序算法 (Sorting) - Go语言实现

## 📝 核心概念
- **基本思想**: 将无序数组按照某种规则排列成有序数组
- **适用场景**: 数据预处理、查找优化、统计分析、算法预处理
- **时间复杂度**: O(n log n) ~ O(n²)
- **空间复杂度**: O(1) ~ O(n)

## 🎯 排序算法分类

### 比较排序
- 快速排序、归并排序、堆排序、冒泡排序、选择排序、插入排序

### 非比较排序
- 计数排序、桶排序、基数排序

### 稳定性
- **稳定**: 归并、插入、冒泡、计数、桶、基数
- **不稳定**: 快速、堆、选择

## 🔑 核心算法实现

### 1. **快速排序 (Quick Sort)**
```go
func quickSort(nums []int, left, right int) {
    if left < right {
        pivotIndex := partition(nums, left, right)
        quickSort(nums, left, pivotIndex-1)
        quickSort(nums, pivotIndex+1, right)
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

// 三路快排（处理重复元素）
func quickSort3Way(nums []int, left, right int) {
    if left >= right {
        return
    }
    
    lt, gt := left, right
    pivot := nums[left]
    i := left + 1
    
    for i <= gt {
        if nums[i] < pivot {
            nums[lt], nums[i] = nums[i], nums[lt]
            lt++
            i++
        } else if nums[i] > pivot {
            nums[i], nums[gt] = nums[gt], nums[i]
            gt--
        } else {
            i++
        }
    }
    
    quickSort3Way(nums, left, lt-1)
    quickSort3Way(nums, gt+1, right)
}
```

### 2. **归并排序 (Merge Sort)**
```go
func mergeSort(nums []int) []int {
    if len(nums) <= 1 {
        return nums
    }
    
    mid := len(nums) / 2
    left := mergeSort(nums[:mid])
    right := mergeSort(nums[mid:])
    
    return merge(left, right)
}

func merge(left, right []int) []int {
    result := make([]int, 0, len(left)+len(right))
    i, j := 0, 0
    
    for i < len(left) && j < len(right) {
        if left[i] <= right[j] {
            result = append(result, left[i])
            i++
        } else {
            result = append(result, right[j])
            j++
        }
    }
    
    // 处理剩余元素
    result = append(result, left[i:]...)
    result = append(result, right[j:]...)
    
    return result
}

// 原地归并排序
func mergeSortInPlace(nums []int, left, right int) {
    if left < right {
        mid := left + (right-left)/2
        mergeSortInPlace(nums, left, mid)
        mergeSortInPlace(nums, mid+1, right)
        mergeInPlace(nums, left, mid, right)
    }
}

func mergeInPlace(nums []int, left, mid, right int) {
    // 创建临时数组
    temp := make([]int, right-left+1)
    i, j, k := left, mid+1, 0
    
    for i <= mid && j <= right {
        if nums[i] <= nums[j] {
            temp[k] = nums[i]
            i++
        } else {
            temp[k] = nums[j]
            j++
        }
        k++
    }
    
    for i <= mid {
        temp[k] = nums[i]
        i++
        k++
    }
    
    for j <= right {
        temp[k] = nums[j]
        j++
        k++
    }
    
    // 复制回原数组
    for i := 0; i < len(temp); i++ {
        nums[left+i] = temp[i]
    }
}
```

### 3. **堆排序 (Heap Sort)**
```go
func heapSort(nums []int) {
    n := len(nums)
    
    // 构建最大堆
    for i := n/2 - 1; i >= 0; i-- {
        heapify(nums, n, i)
    }
    
    // 一个一个取出元素
    for i := n - 1; i > 0; i-- {
        nums[0], nums[i] = nums[i], nums[0]
        heapify(nums, i, 0)
    }
}

func heapify(nums []int, n, i int) {
    largest := i
    left := 2*i + 1
    right := 2*i + 2
    
    if left < n && nums[left] > nums[largest] {
        largest = left
    }
    
    if right < n && nums[right] > nums[largest] {
        largest = right
    }
    
    if largest != i {
        nums[i], nums[largest] = nums[largest], nums[i]
        heapify(nums, n, largest)
    }
}
```

### 4. **计数排序 (Counting Sort)**
```go
func countingSort(nums []int) []int {
    if len(nums) == 0 {
        return nums
    }
    
    // 找到最大值和最小值
    minVal, maxVal := nums[0], nums[0]
    for _, num := range nums {
        if num < minVal {
            minVal = num
        }
        if num > maxVal {
            maxVal = num
        }
    }
    
    // 计数
    count := make([]int, maxVal-minVal+1)
    for _, num := range nums {
        count[num-minVal]++
    }
    
    // 重构数组
    result := make([]int, 0, len(nums))
    for i, cnt := range count {
        for j := 0; j < cnt; j++ {
            result = append(result, i+minVal)
        }
    }
    
    return result
}
```

### 5. **桶排序 (Bucket Sort)**
```go
func bucketSort(nums []float64) {
    if len(nums) <= 1 {
        return
    }
    
    // 创建桶
    bucketCount := len(nums)
    buckets := make([][]float64, bucketCount)
    
    // 分配到桶中
    for _, num := range nums {
        bucketIndex := int(num * float64(bucketCount))
        if bucketIndex >= bucketCount {
            bucketIndex = bucketCount - 1
        }
        buckets[bucketIndex] = append(buckets[bucketIndex], num)
    }
    
    // 对每个桶排序并合并
    index := 0
    for _, bucket := range buckets {
        if len(bucket) > 0 {
            sort.Float64s(bucket) // 使用标准库排序
            for _, val := range bucket {
                nums[index] = val
                index++
            }
        }
    }
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [88. 合并两个有序数组](https://leetcode.cn/problems/merge-sorted-array/) - 归并思想
- [ ] [169. 多数元素](https://leetcode.cn/problems/majority-element/) - 排序应用
- [ ] [242. 有效的字母异位词](https://leetcode.cn/problems/valid-anagram/) - 排序判断
- [ ] [268. 丢失的数字](https://leetcode.cn/problems/missing-number/) - 排序查找
- [ ] [349. 两个数组的交集](https://leetcode.cn/problems/intersection-of-two-arrays/) - 排序去重

### 进阶级 (Medium)
- [ ] [56. 合并区间](https://leetcode.cn/problems/merge-intervals/) - 区间排序
- [ ] [75. 颜色分类](https://leetcode.cn/problems/sort-colors/) - 三路快排
- [ ] [148. 排序链表](https://leetcode.cn/problems/sort-list/) - 链表归并排序
- [ ] [179. 最大数](https://leetcode.cn/problems/largest-number/) - 自定义排序
- [ ] [215. 数组中的第K个最大元素](https://leetcode.cn/problems/kth-largest-element-in-an-array/) - 快速选择
- [ ] [220. 存在重复元素 III](https://leetcode.cn/problems/contains-duplicate-iii/) - 排序+滑动窗口
- [ ] [274. H 指数](https://leetcode.cn/problems/h-index/) - 排序统计
- [ ] [324. 摆动排序 II](https://leetcode.cn/problems/wiggle-sort-ii/) - 特殊排序
- [ ] [347. 前 K 个高频元素](https://leetcode.cn/problems/top-k-frequent-elements/) - 堆排序
- [ ] [451. 根据字符出现频率排序](https://leetcode.cn/problems/sort-characters-by-frequency/) - 计数排序

### 挑战级 (Hard)
- [ ] [164. 最大间距](https://leetcode.cn/problems/maximum-gap/) - 桶排序
- [ ] [315. 计算右侧小于当前元素的个数](https://leetcode.cn/problems/count-of-smaller-numbers-after-self/) - 归并排序
- [ ] [327. 区间和的个数](https://leetcode.cn/problems/count-of-range-sum/) - 归并排序

## 💡 Go语言排序技巧

### 标准库使用
```go
import "sort"

// 基本类型排序
nums := []int{3, 1, 4, 1, 5}
sort.Ints(nums) // 升序

strs := []string{"banana", "apple", "cherry"}
sort.Strings(strs)

// 逆序排序
sort.Sort(sort.Reverse(sort.IntSlice(nums)))

// 自定义排序
type Person struct {
    Name string
    Age  int
}

people := []Person{{"Alice", 25}, {"Bob", 20}}
sort.Slice(people, func(i, j int) bool {
    return people[i].Age < people[j].Age
})

// 稳定排序
sort.SliceStable(people, func(i, j int) bool {
    return people[i].Age < people[j].Age
})
```

### 快速选择算法
```go
// 找第k大的元素
func findKthLargest(nums []int, k int) int {
    return quickSelect(nums, 0, len(nums)-1, len(nums)-k)
}

func quickSelect(nums []int, left, right, k int) int {
    if left == right {
        return nums[left]
    }
    
    pivotIndex := partition(nums, left, right)
    
    if k == pivotIndex {
        return nums[k]
    } else if k < pivotIndex {
        return quickSelect(nums, left, pivotIndex-1, k)
    } else {
        return quickSelect(nums, pivotIndex+1, right, k)
    }
}
```

## ⚠️ 常见陷阱
- **稳定性要求**: 注意题目是否要求稳定排序
- **重复元素**: 处理数组中有大量重复元素的情况
- **内存限制**: 原地排序 vs 额外空间的权衡
- **数据范围**: 选择合适的排序算法
- **特殊情况**: 空数组、单元素数组的处理

## 📊 算法复杂度对比

| 算法 | 时间复杂度(最好) | 时间复杂度(平均) | 时间复杂度(最坏) | 空间复杂度 | 稳定性 |
|------|------------------|------------------|------------------|------------|--------|
| 快速排序 | O(n log n) | O(n log n) | O(n²) | O(log n) | 不稳定 |
| 归并排序 | O(n log n) | O(n log n) | O(n log n) | O(n) | 稳定 |
| 堆排序 | O(n log n) | O(n log n) | O(n log n) | O(1) | 不稳定 |
| 插入排序 | O(n) | O(n²) | O(n²) | O(1) | 稳定 |
| 选择排序 | O(n²) | O(n²) | O(n²) | O(1) | 不稳定 |
| 冒泡排序 | O(n) | O(n²) | O(n²) | O(1) | 稳定 |
| 计数排序 | O(n+k) | O(n+k) | O(n+k) | O(k) | 稳定 |

## 📊 学习进度
- 完成题目：0 / 15
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **掌握基本算法**: 快排、归并、堆排序是重点
2. **理解复杂度**: 不同算法的时空复杂度特点
3. **练习手写代码**: 能够快速实现基本排序算法
4. **学会选择算法**: 根据数据特点选择合适的排序
5. **结合实际应用**: 理解排序在其他算法中的作用

## 🔧 实用排序模板

### 通用比较函数
```go
type Comparator func(i, j interface{}) bool

func genericSort(slice []interface{}, cmp Comparator) {
    sort.Slice(slice, func(i, j int) bool {
        return cmp(slice[i], slice[j])
    })
}
```

### 多关键字排序
```go
type Student struct {
    Name  string
    Score int
    Age   int
}

func sortStudents(students []Student) {
    sort.Slice(students, func(i, j int) bool {
        if students[i].Score != students[j].Score {
            return students[i].Score > students[j].Score // 按分数降序
        }
        return students[i].Age < students[j].Age // 分数相同按年龄升序
    })
}
```
