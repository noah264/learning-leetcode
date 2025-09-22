# 二叉搜索树 (Binary Search Tree) - Go语言实现

## 📝 核心概念
- **基本思想**: 左子树的值 < 根节点值 < 右子树的值
- **适用场景**: 快速查找、范围查询、有序数据维护、动态数据集
- **时间复杂度**: 平均O(log n)，最坏O(n)
- **空间复杂度**: O(n)

## 🌳 BST的性质

### 重要特性
1. **中序遍历**: BST的中序遍历结果是递增序列
2. **查找效率**: 平衡时查找效率接近二分查找
3. **动态性**: 支持动态插入、删除操作
4. **范围查询**: 高效的范围查找能力

## 🔑 基本操作

### 1. **查找操作**
```go
func searchBST(root *TreeNode, val int) *TreeNode {
    if root == nil || root.Val == val {
        return root
    }
    
    if val < root.Val {
        return searchBST(root.Left, val)
    } else {
        return searchBST(root.Right, val)
    }
}

// 迭代版本
func searchBSTIterative(root *TreeNode, val int) *TreeNode {
    for root != nil && root.Val != val {
        if val < root.Val {
            root = root.Left
        } else {
            root = root.Right
        }
    }
    return root
}
```

### 2. **插入操作**
```go
func insertIntoBST(root *TreeNode, val int) *TreeNode {
    if root == nil {
        return &TreeNode{Val: val}
    }
    
    if val < root.Val {
        root.Left = insertIntoBST(root.Left, val)
    } else {
        root.Right = insertIntoBST(root.Right, val)
    }
    
    return root
}

// 迭代版本
func insertIntoBSTIterative(root *TreeNode, val int) *TreeNode {
    if root == nil {
        return &TreeNode{Val: val}
    }
    
    current := root
    for {
        if val < current.Val {
            if current.Left == nil {
                current.Left = &TreeNode{Val: val}
                break
            }
            current = current.Left
        } else {
            if current.Right == nil {
                current.Right = &TreeNode{Val: val}
                break
            }
            current = current.Right
        }
    }
    
    return root
}
```

### 3. **删除操作**
```go
func deleteNode(root *TreeNode, key int) *TreeNode {
    if root == nil {
        return nil
    }
    
    if key < root.Val {
        root.Left = deleteNode(root.Left, key)
    } else if key > root.Val {
        root.Right = deleteNode(root.Right, key)
    } else {
        // 找到要删除的节点
        if root.Left == nil {
            return root.Right
        } else if root.Right == nil {
            return root.Left
        } else {
            // 有两个子节点，找右子树的最小值
            minRight := findMin(root.Right)
            root.Val = minRight.Val
            root.Right = deleteNode(root.Right, minRight.Val)
        }
    }
    
    return root
}

func findMin(root *TreeNode) *TreeNode {
    for root.Left != nil {
        root = root.Left
    }
    return root
}
```

### 4. **验证BST**
```go
func isValidBST(root *TreeNode) bool {
    return validate(root, math.MinInt64, math.MaxInt64)
}

func validate(node *TreeNode, minVal, maxVal int) bool {
    if node == nil {
        return true
    }
    
    if node.Val <= minVal || node.Val >= maxVal {
        return false
    }
    
    return validate(node.Left, minVal, node.Val) &&
           validate(node.Right, node.Val, maxVal)
}

// 中序遍历验证
func isValidBSTInorder(root *TreeNode) bool {
    var prev *TreeNode
    
    var inorder func(*TreeNode) bool
    inorder = func(node *TreeNode) bool {
        if node == nil {
            return true
        }
        
        if !inorder(node.Left) {
            return false
        }
        
        if prev != nil && prev.Val >= node.Val {
            return false
        }
        prev = node
        
        return inorder(node.Right)
    }
    
    return inorder(root)
}
```

## 🔑 高级操作

### 1. **查找前驱和后继**
```go
// 查找前驱（小于当前值的最大值）
func predecessor(root *TreeNode, val int) *TreeNode {
    var pred *TreeNode
    
    for root != nil {
        if root.Val < val {
            pred = root
            root = root.Right
        } else {
            root = root.Left
        }
    }
    
    return pred
}

// 查找后继（大于当前值的最小值）
func successor(root *TreeNode, val int) *TreeNode {
    var succ *TreeNode
    
    for root != nil {
        if root.Val > val {
            succ = root
            root = root.Left
        } else {
            root = root.Right
        }
    }
    
    return succ
}
```

### 2. **范围查询**
```go
func rangeSumBST(root *TreeNode, low int, high int) int {
    if root == nil {
        return 0
    }
    
    sum := 0
    if root.Val >= low && root.Val <= high {
        sum += root.Val
    }
    
    if root.Val > low {
        sum += rangeSumBST(root.Left, low, high)
    }
    
    if root.Val < high {
        sum += rangeSumBST(root.Right, low, high)
    }
    
    return sum
}

// 获取范围内所有节点
func searchRange(root *TreeNode, low int, high int) []int {
    var result []int
    
    var dfs func(*TreeNode)
    dfs = func(node *TreeNode) {
        if node == nil {
            return
        }
        
        if node.Val >= low && node.Val <= high {
            result = append(result, node.Val)
        }
        
        if node.Val > low {
            dfs(node.Left)
        }
        
        if node.Val < high {
            dfs(node.Right)
        }
    }
    
    dfs(root)
    return result
}
```

### 3. **第K小/大元素**
```go
func kthSmallest(root *TreeNode, k int) int {
    count := 0
    result := 0
    
    var inorder func(*TreeNode)
    inorder = func(node *TreeNode) {
        if node == nil || count >= k {
            return
        }
        
        inorder(node.Left)
        
        count++
        if count == k {
            result = node.Val
            return
        }
        
        inorder(node.Right)
    }
    
    inorder(root)
    return result
}

// 优化版本：使用栈迭代
func kthSmallestIterative(root *TreeNode, k int) int {
    stack := []*TreeNode{}
    current := root
    
    for current != nil || len(stack) > 0 {
        for current != nil {
            stack = append(stack, current)
            current = current.Left
        }
        
        current = stack[len(stack)-1]
        stack = stack[:len(stack)-1]
        
        k--
        if k == 0 {
            return current.Val
        }
        
        current = current.Right
    }
    
    return -1
}
```

### 4. **BST与数组转换**
```go
// 将有序数组转换为平衡BST
func sortedArrayToBST(nums []int) *TreeNode {
    if len(nums) == 0 {
        return nil
    }
    
    return buildBST(nums, 0, len(nums)-1)
}

func buildBST(nums []int, left, right int) *TreeNode {
    if left > right {
        return nil
    }
    
    mid := left + (right-left)/2
    root := &TreeNode{Val: nums[mid]}
    
    root.Left = buildBST(nums, left, mid-1)
    root.Right = buildBST(nums, mid+1, right)
    
    return root
}

// BST转换为有序数组
func bstToArray(root *TreeNode) []int {
    var result []int
    
    var inorder func(*TreeNode)
    inorder = func(node *TreeNode) {
        if node == nil {
            return
        }
        
        inorder(node.Left)
        result = append(result, node.Val)
        inorder(node.Right)
    }
    
    inorder(root)
    return result
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [108. 将有序数组转换为二叉搜索树](https://leetcode.cn/problems/convert-sorted-array-to-binary-search-tree/) - 构造平衡BST
- [ ] [235. 二叉搜索树的最近公共祖先](https://leetcode.cn/problems/lowest-common-ancestor-of-a-binary-search-tree/) - 利用BST性质
- [ ] [270. 最接近的二叉搜索树值](https://leetcode.cn/problems/closest-binary-search-tree-value/) - BST查找
- [ ] [501. 二叉搜索树中的众数](https://leetcode.cn/problems/find-mode-in-binary-search-tree/) - 中序遍历
- [ ] [530. 二叉搜索树的最小绝对差](https://leetcode.cn/problems/minimum-absolute-difference-in-bst/) - 中序遍历
- [ ] [700. 二叉搜索树中的搜索](https://leetcode.cn/problems/search-in-a-binary-search-tree/) - 基础搜索
- [ ] [783. 二叉搜索树节点最小距离](https://leetcode.cn/problems/minimum-distance-between-bst-nodes/) - 中序遍历

### 进阶级 (Medium)
- [ ] [98. 验证二叉搜索树](https://leetcode.cn/problems/validate-binary-search-tree/) - BST验证
- [ ] [173. 二叉搜索树迭代器](https://leetcode.cn/problems/binary-search-tree-iterator/) - 迭代器设计
- [ ] [230. 二叉搜索树中第K小的元素](https://leetcode.cn/problems/kth-smallest-element-in-a-bst/) - 第K小
- [ ] [285. 二叉搜索树中的中序后继](https://leetcode.cn/problems/inorder-successor-in-bst/) - 后继查找
- [ ] [450. 删除二叉搜索树中的节点](https://leetcode.cn/problems/delete-node-in-a-bst/) - 删除操作
- [ ] [701. 二叉搜索树中的插入操作](https://leetcode.cn/problems/insert-into-a-binary-search-tree/) - 插入操作
- [ ] [938. 二叉搜索树的范围和](https://leetcode.cn/problems/range-sum-of-bst/) - 范围查询
- [ ] [1038. 从二叉搜索树到更大和树](https://leetcode.cn/problems/binary-search-tree-to-greater-sum-tree/) - 树变换

### 挑战级 (Hard)
- [ ] [99. 恢复二叉搜索树](https://leetcode.cn/problems/recover-binary-search-tree/) - BST修复
- [ ] [272. 最接近的二叉搜索树值 II](https://leetcode.cn/problems/closest-binary-search-tree-value-ii/) - K个最近值
- [ ] [333. 最大BST子树](https://leetcode.cn/problems/largest-bst-subtree/) - 最大子BST

## 💡 常见技巧

### BST优化技巧
```go
// 1. 利用BST性质剪枝
func searchBSTOptimized(root *TreeNode, val int) *TreeNode {
    for root != nil {
        if val == root.Val {
            return root
        } else if val < root.Val {
            root = root.Left  // 只搜索左子树
        } else {
            root = root.Right // 只搜索右子树
        }
    }
    return nil
}

// 2. 中序遍历的应用
func getBSTSequence(root *TreeNode) []int {
    var result []int
    
    var inorder func(*TreeNode)
    inorder = func(node *TreeNode) {
        if node == nil {
            return
        }
        inorder(node.Left)
        result = append(result, node.Val)
        inorder(node.Right)
    }
    
    inorder(root)
    return result // 自动有序
}

// 3. Morris中序遍历（O(1)空间）
func morrisInorder(root *TreeNode) []int {
    var result []int
    current := root
    
    for current != nil {
        if current.Left == nil {
            result = append(result, current.Val)
            current = current.Right
        } else {
            predecessor := current.Left
            for predecessor.Right != nil && predecessor.Right != current {
                predecessor = predecessor.Right
            }
            
            if predecessor.Right == nil {
                predecessor.Right = current
                current = current.Left
            } else {
                predecessor.Right = nil
                result = append(result, current.Val)
                current = current.Right
            }
        }
    }
    
    return result
}
```

## ⚠️ 常见陷阱
- **重复值处理**: BST通常不允许重复值
- **平衡性**: 退化为链表时性能下降
- **边界值**: 使用math.MinInt64和math.MaxInt64时注意溢出
- **中序遍历**: 必须按左-根-右的顺序
- **删除操作**: 有两个子节点时的处理较复杂

## 📊 学习进度
- 完成题目：0 / 18
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **理解性质**: 深刻理解BST的基本性质
2. **掌握操作**: 熟练掌握增删改查四大操作
3. **利用有序性**: 充分利用中序遍历的有序性
4. **注意平衡**: 了解BST退化的情况
5. **优化查询**: 学会利用BST性质优化搜索

## 🔧 BST操作模板

### BST基础操作类
```go
type BST struct {
    root *TreeNode
}

func (bst *BST) Search(val int) *TreeNode {
    return searchBST(bst.root, val)
}

func (bst *BST) Insert(val int) {
    bst.root = insertIntoBST(bst.root, val)
}

func (bst *BST) Delete(val int) {
    bst.root = deleteNode(bst.root, val)
}

func (bst *BST) InorderTraversal() []int {
    return bstToArray(bst.root)
}

func (bst *BST) FindMin() *TreeNode {
    if bst.root == nil {
        return nil
    }
    return findMin(bst.root)
}

func (bst *BST) FindMax() *TreeNode {
    if bst.root == nil {
        return nil
    }
    current := bst.root
    for current.Right != nil {
        current = current.Right
    }
    return current
}
```
