# 堆 (Heap) - Go语言实现

## 📝 核心概念
- **基本思想**: 完全二叉树结构，满足堆性质（父节点总是比子节点大/小）
- **适用场景**: 优先队列、TopK问题、堆排序、动态中位数
- **时间复杂度**: 插入O(log n)，删除O(log n)，查找最值O(1)
- **空间复杂度**: O(n)

## 🏗️ 堆的类型

### 1. **最大堆 (Max Heap)**
- 父节点值 ≥ 子节点值
- 根节点是最大值

### 2. **最小堆 (Min Heap)**  
- 父节点值 ≤ 子节点值
- 根节点是最小值

## 🔑 Go语言堆实现

### 使用标准库 container/heap
```go
import (
    "container/heap"
)

// 最小堆
type IntHeap []int

func (h IntHeap) Len() int           { return len(h) }
func (h IntHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h IntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IntHeap) Push(x interface{}) {
    *h = append(*h, x.(int))
}

func (h *IntHeap) Pop() interface{} {
    old := *h
    n := len(old)
    x := old[n-1]
    *h = old[0 : n-1]
    return x
}

// 使用示例
func heapExample() {
    h := &IntHeap{2, 1, 5, 3}
    heap.Init(h)
    heap.Push(h, 4)
    
    for h.Len() > 0 {
        fmt.Printf("%d ", heap.Pop(h))
    }
    // 输出: 1 2 3 4 5
}

// 最大堆
type MaxIntHeap []int

func (h MaxIntHeap) Len() int           { return len(h) }
func (h MaxIntHeap) Less(i, j int) bool { return h[i] > h[j] } // 注意这里是 >
func (h MaxIntHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MaxIntHeap) Push(x interface{}) {
    *h = append(*h, x.(int))
}

func (h *MaxIntHeap) Pop() interface{} {
    old := *h
    n := len(old)
    x := old[n-1]
    *h = old[0 : n-1]
    return x
}
```

### 自定义结构体堆
```go
type Item struct {
    Value    string
    Priority int
    Index    int
}

type PriorityQueue []*Item

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
    return pq[i].Priority > pq[j].Priority // 高优先级先出
}

func (pq PriorityQueue) Swap(i, j int) {
    pq[i], pq[j] = pq[j], pq[i]
    pq[i].Index = i
    pq[j].Index = j
}

func (pq *PriorityQueue) Push(x interface{}) {
    n := len(*pq)
    item := x.(*Item)
    item.Index = n
    *pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() interface{} {
    old := *pq
    n := len(old)
    item := old[n-1]
    old[n-1] = nil  // 避免内存泄漏
    item.Index = -1 // 标记已删除
    *pq = old[0 : n-1]
    return item
}

// 更新优先级
func (pq *PriorityQueue) Update(item *Item, value string, priority int) {
    item.Value = value
    item.Priority = priority
    heap.Fix(pq, item.Index)
}
```

## 🔑 解题模式

### 1. **TopK问题**
```go
// 前K个高频元素
func topKFrequent(nums []int, k int) []int {
    // 统计频次
    count := make(map[int]int)
    for _, num := range nums {
        count[num]++
    }
    
    // 使用最小堆维护前K个高频元素
    h := &FreqHeap{}
    heap.Init(h)
    
    for num, freq := range count {
        heap.Push(h, FreqItem{num, freq})
        if h.Len() > k {
            heap.Pop(h)
        }
    }
    
    result := make([]int, k)
    for i := k - 1; i >= 0; i-- {
        result[i] = heap.Pop(h).(FreqItem).num
    }
    
    return result
}

type FreqItem struct {
    num  int
    freq int
}

type FreqHeap []FreqItem

func (h FreqHeap) Len() int           { return len(h) }
func (h FreqHeap) Less(i, j int) bool { return h[i].freq < h[j].freq }
func (h FreqHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *FreqHeap) Push(x interface{}) {
    *h = append(*h, x.(FreqItem))
}

func (h *FreqHeap) Pop() interface{} {
    old := *h
    n := len(old)
    x := old[n-1]
    *h = old[0 : n-1]
    return x
}
```

### 2. **数据流中的中位数**
```go
type MedianFinder struct {
    maxHeap *MaxIntHeap // 存储较小的一半，最大堆
    minHeap *IntHeap    // 存储较大的一半，最小堆
}

func Constructor() MedianFinder {
    maxHeap := &MaxIntHeap{}
    minHeap := &IntHeap{}
    heap.Init(maxHeap)
    heap.Init(minHeap)
    
    return MedianFinder{maxHeap, minHeap}
}

func (this *MedianFinder) AddNum(num int) {
    if this.maxHeap.Len() == 0 || num <= (*this.maxHeap)[0] {
        heap.Push(this.maxHeap, num)
    } else {
        heap.Push(this.minHeap, num)
    }
    
    // 平衡两个堆
    if this.maxHeap.Len() > this.minHeap.Len()+1 {
        heap.Push(this.minHeap, heap.Pop(this.maxHeap))
    } else if this.minHeap.Len() > this.maxHeap.Len()+1 {
        heap.Push(this.maxHeap, heap.Pop(this.minHeap))
    }
}

func (this *MedianFinder) FindMedian() float64 {
    if this.maxHeap.Len() == this.minHeap.Len() {
        return float64((*this.maxHeap)[0]+(*this.minHeap)[0]) / 2.0
    } else if this.maxHeap.Len() > this.minHeap.Len() {
        return float64((*this.maxHeap)[0])
    } else {
        return float64((*this.minHeap)[0])
    }
}
```

### 3. **合并K个有序链表**
```go
func mergeKLists(lists []*ListNode) *ListNode {
    if len(lists) == 0 {
        return nil
    }
    
    h := &ListNodeHeap{}
    heap.Init(h)
    
    // 将每个链表的头节点加入堆
    for _, list := range lists {
        if list != nil {
            heap.Push(h, list)
        }
    }
    
    dummy := &ListNode{}
    current := dummy
    
    for h.Len() > 0 {
        node := heap.Pop(h).(*ListNode)
        current.Next = node
        current = current.Next
        
        if node.Next != nil {
            heap.Push(h, node.Next)
        }
    }
    
    return dummy.Next
}

type ListNodeHeap []*ListNode

func (h ListNodeHeap) Len() int           { return len(h) }
func (h ListNodeHeap) Less(i, j int) bool { return h[i].Val < h[j].Val }
func (h ListNodeHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *ListNodeHeap) Push(x interface{}) {
    *h = append(*h, x.(*ListNode))
}

func (h *ListNodeHeap) Pop() interface{} {
    old := *h
    n := len(old)
    x := old[n-1]
    *h = old[0 : n-1]
    return x
}
```

### 4. **滑动窗口最大值**
```go
func maxSlidingWindow(nums []int, k int) []int {
    n := len(nums)
    result := make([]int, n-k+1)
    
    h := &IndexHeap{}
    heap.Init(h)
    
    for i := 0; i < n; i++ {
        heap.Push(h, IndexValue{i, nums[i]})
        
        // 移除窗口外的元素
        for h.Len() > 0 && (*h)[0].index <= i-k {
            heap.Pop(h)
        }
        
        if i >= k-1 {
            result[i-k+1] = (*h)[0].value
        }
    }
    
    return result
}

type IndexValue struct {
    index int
    value int
}

type IndexHeap []IndexValue

func (h IndexHeap) Len() int           { return len(h) }
func (h IndexHeap) Less(i, j int) bool { return h[i].value > h[j].value } // 最大堆
func (h IndexHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *IndexHeap) Push(x interface{}) {
    *h = append(*h, x.(IndexValue))
}

func (h *IndexHeap) Pop() interface{} {
    old := *h
    n := len(old)
    x := old[n-1]
    *h = old[0 : n-1]
    return x
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [703. 数据流中的第K大元素](https://leetcode.cn/problems/kth-largest-element-in-a-stream/) - 最小堆维护
- [ ] [1046. 最后一块石头的重量](https://leetcode.cn/problems/last-stone-weight/) - 最大堆应用

### 进阶级 (Medium)
- [ ] [215. 数组中的第K个最大元素](https://leetcode.cn/problems/kth-largest-element-in-an-array/) - 快速选择vs堆
- [ ] [295. 数据流的中位数](https://leetcode.cn/problems/find-median-from-data-stream/) - 双堆经典
- [ ] [347. 前 K 个高频元素](https://leetcode.cn/problems/top-k-frequent-elements/) - TopK问题
- [ ] [378. 有序矩阵中第K小的元素](https://leetcode.cn/problems/kth-smallest-element-in-a-sorted-matrix/) - 堆+矩阵
- [ ] [451. 根据字符出现频率排序](https://leetcode.cn/problems/sort-characters-by-frequency/) - 频率堆
- [ ] [692. 前K个高频单词](https://leetcode.cn/problems/top-k-frequent-words/) - 自定义比较
- [ ] [973. 最接近原点的 K 个点](https://leetcode.cn/problems/k-closest-points-to-origin/) - 距离堆

### 挑战级 (Hard)
- [ ] [23. 合并K个升序链表](https://leetcode.cn/problems/merge-k-sorted-lists/) - 链表+堆
- [ ] [239. 滑动窗口最大值](https://leetcode.cn/problems/sliding-window-maximum/) - 单调队列vs堆
- [ ] [218. 天际线问题](https://leetcode.cn/problems/the-skyline-problem/) - 复杂堆应用
- [ ] [355. 设计推特](https://leetcode.cn/problems/design-twitter/) - 多路归并
- [ ] [407. 接雨水 II](https://leetcode.cn/problems/trapping-rain-water-ii/) - 3D接雨水
- [ ] [632. 最小区间](https://leetcode.cn/problems/smallest-range-covering-elements-from-k-lists/) - 多指针+堆

## 💡 常见技巧

### Go语言堆优化
```go
// 1. 预分配堆容量
h := make(IntHeap, 0, expectedSize)
heap.Init(&h)

// 2. 固定大小的TopK堆
type TopKHeap struct {
    data []int
    k    int
}

func (h *TopKHeap) Add(val int) {
    if len(h.data) < h.k {
        heap.Push(&IntHeap(h.data), val)
    } else if val > h.data[0] {
        h.data[0] = val
        heap.Fix(&IntHeap(h.data), 0)
    }
}

// 3. 懒删除技巧
type LazyHeap struct {
    heap.Interface
    deleted map[interface{}]bool
}

func (h *LazyHeap) PopValid() interface{} {
    for h.Len() > 0 {
        top := heap.Pop(h.Interface)
        if !h.deleted[top] {
            return top
        }
    }
    return nil
}
```

## ⚠️ 常见陷阱
- **堆的初始化**: 使用前必须调用heap.Init()
- **接口实现**: 必须实现所有heap.Interface方法
- **索引越界**: Pop空堆会panic
- **内存泄漏**: 大结构体需要及时设为nil
- **比较函数**: Less方法决定了堆的类型（最大/最小）

## 📊 学习进度
- 完成题目：0 / 12
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **理解堆性质**: 掌握完全二叉树和堆序性质
2. **熟练标准库**: container/heap的使用方法
3. **掌握应用场景**: TopK、优先队列、数据流问题
4. **注意时间复杂度**: 堆操作的复杂度分析
5. **练习自定义比较**: 复杂数据结构的堆实现

## 🔧 实用堆模板

### 通用堆模板
```go
// 可以处理任意类型的堆
type GenericHeap struct {
    data []interface{}
    less func(i, j interface{}) bool
}

func NewGenericHeap(less func(i, j interface{}) bool) *GenericHeap {
    h := &GenericHeap{less: less}
    heap.Init(h)
    return h
}

func (h *GenericHeap) Len() int { return len(h.data) }
func (h *GenericHeap) Less(i, j int) bool { return h.less(h.data[i], h.data[j]) }
func (h *GenericHeap) Swap(i, j int) { h.data[i], h.data[j] = h.data[j], h.data[i] }

func (h *GenericHeap) Push(x interface{}) {
    h.data = append(h.data, x)
}

func (h *GenericHeap) Pop() interface{} {
    old := h.data
    n := len(old)
    x := old[n-1]
    h.data = old[0 : n-1]
    return x
}

func (h *GenericHeap) Top() interface{} {
    if len(h.data) == 0 {
        return nil
    }
    return h.data[0]
}

func (h *GenericHeap) Add(x interface{}) {
    heap.Push(h, x)
}

func (h *GenericHeap) Remove() interface{} {
    return heap.Pop(h)
}
```
