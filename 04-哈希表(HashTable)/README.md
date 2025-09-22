# 哈希表 (HashTable) - Go语言实现

## 📝 核心概念
- **基本思想**: 通过哈希函数将key映射到数组索引，实现O(1)查找
- **适用场景**: 快速查找、去重、计数、缓存、映射关系
- **时间复杂度**: 查找/插入/删除 平均O(1)，最坏O(n)
- **空间复杂度**: O(n)

## 🏗️ Go语言实现

### 基本哈希表操作
```go
// 1. 创建和使用map
m := make(map[string]int)
m["key1"] = 1
m["key2"] = 2

// 2. 检查key是否存在
if val, exists := m["key1"]; exists {
    fmt.Printf("key1 exists, value: %d\n", val)
}

// 3. 删除元素
delete(m, "key1")

// 4. 遍历map
for key, val := range m {
    fmt.Printf("%s: %d\n", key, val)
}

// 5. 获取map长度
fmt.Printf("map size: %d\n", len(m))
```

### 自定义哈希表
```go
// 链式法解决冲突的哈希表
type HashNode struct {
    Key   string
    Value int
    Next  *HashNode
}

type HashTable struct {
    buckets []*HashNode
    size    int
}

func NewHashTable(size int) *HashTable {
    return &HashTable{
        buckets: make([]*HashNode, size),
        size:    size,
    }
}

func (ht *HashTable) hash(key string) int {
    hash := 0
    for _, char := range key {
        hash = (hash*31 + int(char)) % ht.size
    }
    return hash
}

func (ht *HashTable) Put(key string, value int) {
    index := ht.hash(key)
    node := ht.buckets[index]
    
    // 查找是否已存在
    for node != nil {
        if node.Key == key {
            node.Value = value
            return
        }
        node = node.Next
    }
    
    // 插入新节点
    newNode := &HashNode{Key: key, Value: value, Next: ht.buckets[index]}
    ht.buckets[index] = newNode
}

func (ht *HashTable) Get(key string) (int, bool) {
    index := ht.hash(key)
    node := ht.buckets[index]
    
    for node != nil {
        if node.Key == key {
            return node.Value, true
        }
        node = node.Next
    }
    
    return 0, false
}
```

## 🔑 解题模式

### 1. **频次统计**
```go
func characterReplacement(s string, k int) int {
    count := make(map[byte]int)
    left := 0
    maxCount := 0
    result := 0
    
    for right := 0; right < len(s); right++ {
        count[s[right]]++
        maxCount = max(maxCount, count[s[right]])
        
        // 窗口大小 - 最高频字符数 > k 时缩小窗口
        if right-left+1-maxCount > k {
            count[s[left]]--
            left++
        }
        
        result = max(result, right-left+1)
    }
    
    return result
}
```

### 2. **两数之和类型**
```go
func twoSum(nums []int, target int) []int {
    numMap := make(map[int]int) // value -> index
    
    for i, num := range nums {
        complement := target - num
        if idx, exists := numMap[complement]; exists {
            return []int{idx, i}
        }
        numMap[num] = i
    }
    
    return nil
}
```

### 3. **字符串匹配**
```go
func groupAnagrams(strs []string) [][]string {
    groups := make(map[string][]string)
    
    for _, str := range strs {
        // 使用排序后的字符串作为key
        key := sortString(str)
        groups[key] = append(groups[key], str)
    }
    
    var result [][]string
    for _, group := range groups {
        result = append(result, group)
    }
    
    return result
}

func sortString(s string) string {
    chars := []byte(s)
    sort.Slice(chars, func(i, j int) bool {
        return chars[i] < chars[j]
    })
    return string(chars)
}
```

### 4. **前缀和哈希**
```go
func subarraySum(nums []int, k int) int {
    count := 0
    sum := 0
    prefixSum := make(map[int]int)
    prefixSum[0] = 1 // 前缀和为0出现1次
    
    for _, num := range nums {
        sum += num
        // 查找 sum - k 是否存在
        if cnt, exists := prefixSum[sum-k]; exists {
            count += cnt
        }
        prefixSum[sum]++
    }
    
    return count
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [1. 两数之和](https://leetcode.cn/problems/two-sum/) - 哈希表经典入门
- [ ] [217. 存在重复元素](https://leetcode.cn/problems/contains-duplicate/) - 去重
- [ ] [242. 有效的字母异位词](https://leetcode.cn/problems/valid-anagram/) - 字符计数
- [ ] [349. 两个数组的交集](https://leetcode.cn/problems/intersection-of-two-arrays/) - 集合操作
- [ ] [350. 两个数组的交集 II](https://leetcode.cn/problems/intersection-of-two-arrays-ii/) - 计数交集
- [ ] [383. 赎金信](https://leetcode.cn/problems/ransom-note/) - 字符统计
- [ ] [705. 设计哈希集合](https://leetcode.cn/problems/design-hashset/) - 设计题

### 进阶级 (Medium)
- [ ] [3. 无重复字符的最长子串](https://leetcode.cn/problems/longest-substring-without-repeating-characters/) - 滑动窗口+哈希
- [ ] [15. 三数之和](https://leetcode.cn/problems/3sum/) - 哈希+双指针
- [ ] [49. 字母异位词分组](https://leetcode.cn/problems/group-anagrams/) - 分组映射
- [ ] [128. 最长连续序列](https://leetcode.cn/problems/longest-consecutive-sequence/) - 序列查找
- [ ] [138. 复制带随机指针的链表](https://leetcode.cn/problems/copy-list-with-random-pointer/) - 映射关系
- [ ] [347. 前 K 个高频元素](https://leetcode.cn/problems/top-k-frequent-elements/) - 频次统计
- [ ] [560. 和为K的子数组](https://leetcode.cn/problems/subarray-sum-equals-k/) - 前缀和
- [ ] [36. 有效的数独](https://leetcode.cn/problems/valid-sudoku/) - 多维哈希

### 挑战级 (Hard)
- [ ] [41. 缺失的第一个正数](https://leetcode.cn/problems/first-missing-positive/) - 数组作哈希表
- [ ] [149. 直线上最多的点数](https://leetcode.cn/problems/max-points-on-a-line/) - 复杂哈希
- [ ] [146. LRU 缓存](https://leetcode.cn/problems/lru-cache/) - 哈希+双链表

## 💡 常见技巧

### Go语言哈希表特性
```go
// 1. 零值处理
var m map[string]int  // m是nil，不能直接使用
m = make(map[string]int)  // 初始化后可以使用

// 2. 判断key是否存在
if val, ok := m["key"]; ok {
    // key存在，val是对应的值
} else {
    // key不存在，val是零值
}

// 3. 删除不存在的key是安全的
delete(m, "nonexistent")  // 不会panic

// 4. map是引用类型
func modifyMap(m map[string]int) {
    m["new"] = 1  // 会修改原map
}

// 5. 遍历map是无序的
for k, v := range m {
    // 每次遍历顺序可能不同
}
```

### 常用哈希技巧
- **字符频次**: 统计字符或数字出现次数
- **映射关系**: 建立一对一或一对多的映射
- **去重**: 利用map的key唯一性
- **缓存**: 存储计算结果避免重复计算
- **分组**: 按某种规则将元素分组

## ⚠️ 常见陷阱
- **nil map操作**: 未初始化的map不能写入，但可以读取（返回零值）
- **并发安全**: Go的map不是并发安全的，需要sync.Map或加锁
- **key类型限制**: key必须是可比较类型（不能是slice、map、function）
- **内存泄漏**: 大map删除元素后内存可能不会立即释放
- **哈希冲突**: 虽然Go内部处理，但要理解性能影响

## 📊 学习进度
- 完成题目：0 / 16
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **理解哈希原理**: 掌握哈希函数和冲突处理
2. **熟练Go map**: 掌握map的创建、操作、遍历
3. **掌握应用场景**: 何时使用哈希表解决问题
4. **练习设计题**: 实现LRU、LFU等缓存结构
5. **注意边界条件**: 处理空map、不存在的key等情况

## 🔧 实用代码模板

### 字符计数模板
```go
func charCount(s string) map[rune]int {
    count := make(map[rune]int)
    for _, char := range s {
        count[char]++
    }
    return count
}
```

### 数组去重模板
```go
func removeDuplicates(nums []int) []int {
    seen := make(map[int]bool)
    var result []int
    
    for _, num := range nums {
        if !seen[num] {
            seen[num] = true
            result = append(result, num)
        }
    }
    
    return result
}
```

### 分组模板
```go
func groupBy(items []string, keyFunc func(string) string) map[string][]string {
    groups := make(map[string][]string)
    
    for _, item := range items {
        key := keyFunc(item)
        groups[key] = append(groups[key], item)
    }
    
    return groups
}
```
