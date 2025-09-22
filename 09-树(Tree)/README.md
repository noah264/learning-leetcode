# 树 (Tree) - Go语言实现

## 📝 核心概念
- **基本思想**: 非线性的分层数据结构，由节点和边组成
- **适用场景**: 表示层次关系、快速查找、表达式解析、文件系统
- **时间复杂度**: 查找/插入/删除 O(log n) ~ O(n)
- **空间复杂度**: O(n)

## 🌳 树的基本结构

### 二叉树节点定义
```go
type TreeNode struct {
    Val   int
    Left  *TreeNode
    Right *TreeNode
}

// 创建新节点
func NewTreeNode(val int) *TreeNode {
    return &TreeNode{Val: val}
}

// N叉树节点定义
type NaryNode struct {
    Val      int
    Children []*NaryNode
}
```

### 树的遍历算法

#### 1. **深度优先遍历 (DFS)**
```go
// 前序遍历：根 -> 左 -> 右
func preorderTraversal(root *TreeNode) []int {
    var result []int
    var dfs func(*TreeNode)
    
    dfs = func(node *TreeNode) {
        if node == nil {
            return
        }
        result = append(result, node.Val)
        dfs(node.Left)
        dfs(node.Right)
    }
    
    dfs(root)
    return result
}

// 中序遍历：左 -> 根 -> 右
func inorderTraversal(root *TreeNode) []int {
    var result []int
    var dfs func(*TreeNode)
    
    dfs = func(node *TreeNode) {
        if node == nil {
            return
        }
        dfs(node.Left)
        result = append(result, node.Val)
        dfs(node.Right)
    }
    
    dfs(root)
    return result
}

// 后序遍历：左 -> 右 -> 根
func postorderTraversal(root *TreeNode) []int {
    var result []int
    var dfs func(*TreeNode)
    
    dfs = func(node *TreeNode) {
        if node == nil {
            return
        }
        dfs(node.Left)
        dfs(node.Right)
        result = append(result, node.Val)
    }
    
    dfs(root)
    return result
}
```

#### 2. **迭代遍历**
```go
// 前序遍历（迭代）
func preorderIterative(root *TreeNode) []int {
    if root == nil {
        return []int{}
    }
    
    var result []int
    stack := []*TreeNode{root}
    
    for len(stack) > 0 {
        node := stack[len(stack)-1]
        stack = stack[:len(stack)-1]
        
        result = append(result, node.Val)
        
        // 右子树先入栈
        if node.Right != nil {
            stack = append(stack, node.Right)
        }
        if node.Left != nil {
            stack = append(stack, node.Left)
        }
    }
    
    return result
}

// 中序遍历（迭代）
func inorderIterative(root *TreeNode) []int {
    var result []int
    var stack []*TreeNode
    current := root
    
    for current != nil || len(stack) > 0 {
        // 到达最左节点
        for current != nil {
            stack = append(stack, current)
            current = current.Left
        }
        
        // 处理节点
        current = stack[len(stack)-1]
        stack = stack[:len(stack)-1]
        result = append(result, current.Val)
        
        // 转向右子树
        current = current.Right
    }
    
    return result
}
```

#### 3. **广度优先遍历 (BFS)**
```go
// 层序遍历
func levelOrder(root *TreeNode) [][]int {
    if root == nil {
        return [][]int{}
    }
    
    var result [][]int
    queue := []*TreeNode{root}
    
    for len(queue) > 0 {
        levelSize := len(queue)
        var level []int
        
        for i := 0; i < levelSize; i++ {
            node := queue[0]
            queue = queue[1:]
            level = append(level, node.Val)
            
            if node.Left != nil {
                queue = append(queue, node.Left)
            }
            if node.Right != nil {
                queue = append(queue, node.Right)
            }
        }
        
        result = append(result, level)
    }
    
    return result
}
```

## 🔑 解题模式

### 1. **树的属性计算**
```go
// 计算树的最大深度
func maxDepth(root *TreeNode) int {
    if root == nil {
        return 0
    }
    
    leftDepth := maxDepth(root.Left)
    rightDepth := maxDepth(root.Right)
    
    return max(leftDepth, rightDepth) + 1
}

// 判断是否为平衡二叉树
func isBalanced(root *TreeNode) bool {
    var dfs func(*TreeNode) int
    
    dfs = func(node *TreeNode) int {
        if node == nil {
            return 0
        }
        
        leftHeight := dfs(node.Left)
        if leftHeight == -1 {
            return -1
        }
        
        rightHeight := dfs(node.Right)
        if rightHeight == -1 {
            return -1
        }
        
        if abs(leftHeight-rightHeight) > 1 {
            return -1
        }
        
        return max(leftHeight, rightHeight) + 1
    }
    
    return dfs(root) != -1
}
```

### 2. **路径相关问题**
```go
// 二叉树的最大路径和
func maxPathSum(root *TreeNode) int {
    maxSum := root.Val
    
    var dfs func(*TreeNode) int
    dfs = func(node *TreeNode) int {
        if node == nil {
            return 0
        }
        
        leftGain := max(dfs(node.Left), 0)
        rightGain := max(dfs(node.Right), 0)
        
        // 当前节点的最大路径和
        currentMax := node.Val + leftGain + rightGain
        maxSum = max(maxSum, currentMax)
        
        // 返回当前节点能贡献的最大路径和
        return node.Val + max(leftGain, rightGain)
    }
    
    dfs(root)
    return maxSum
}

// 路径总和
func hasPathSum(root *TreeNode, targetSum int) bool {
    if root == nil {
        return false
    }
    
    if root.Left == nil && root.Right == nil {
        return root.Val == targetSum
    }
    
    return hasPathSum(root.Left, targetSum-root.Val) ||
           hasPathSum(root.Right, targetSum-root.Val)
}
```

### 3. **树的构造**
```go
// 从前序和中序构造二叉树
func buildTree(preorder []int, inorder []int) *TreeNode {
    if len(preorder) == 0 {
        return nil
    }
    
    // 建立中序遍历的值到索引的映射
    inorderMap := make(map[int]int)
    for i, val := range inorder {
        inorderMap[val] = i
    }
    
    var build func(int, int, int, int) *TreeNode
    build = func(preStart, preEnd, inStart, inEnd int) *TreeNode {
        if preStart > preEnd {
            return nil
        }
        
        rootVal := preorder[preStart]
        root := &TreeNode{Val: rootVal}
        
        inRootIndex := inorderMap[rootVal]
        leftSize := inRootIndex - inStart
        
        root.Left = build(preStart+1, preStart+leftSize, inStart, inRootIndex-1)
        root.Right = build(preStart+leftSize+1, preEnd, inRootIndex+1, inEnd)
        
        return root
    }
    
    return build(0, len(preorder)-1, 0, len(inorder)-1)
}
```

### 4. **树的序列化**
```go
// 序列化二叉树
func serialize(root *TreeNode) string {
    var vals []string
    
    var dfs func(*TreeNode)
    dfs = func(node *TreeNode) {
        if node == nil {
            vals = append(vals, "null")
            return
        }
        vals = append(vals, strconv.Itoa(node.Val))
        dfs(node.Left)
        dfs(node.Right)
    }
    
    dfs(root)
    return strings.Join(vals, ",")
}

// 反序列化二叉树
func deserialize(data string) *TreeNode {
    vals := strings.Split(data, ",")
    index := 0
    
    var build func() *TreeNode
    build = func() *TreeNode {
        if index >= len(vals) || vals[index] == "null" {
            index++
            return nil
        }
        
        val, _ := strconv.Atoi(vals[index])
        index++
        
        node := &TreeNode{Val: val}
        node.Left = build()
        node.Right = build()
        
        return node
    }
    
    return build()
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [94. 二叉树的中序遍历](https://leetcode.cn/problems/binary-tree-inorder-traversal/) - 基础遍历
- [ ] [100. 相同的树](https://leetcode.cn/problems/same-tree/) - 递归比较
- [ ] [101. 对称二叉树](https://leetcode.cn/problems/symmetric-tree/) - 对称判断
- [ ] [104. 二叉树的最大深度](https://leetcode.cn/problems/maximum-depth-of-binary-tree/) - 深度计算
- [ ] [110. 平衡二叉树](https://leetcode.cn/problems/balanced-binary-tree/) - 平衡判断
- [ ] [111. 二叉树的最小深度](https://leetcode.cn/problems/minimum-depth-of-binary-tree/) - 最小深度
- [ ] [112. 路径总和](https://leetcode.cn/problems/path-sum/) - 路径问题
- [ ] [144. 二叉树的前序遍历](https://leetcode.cn/problems/binary-tree-preorder-traversal/) - 前序遍历
- [ ] [145. 二叉树的后序遍历](https://leetcode.cn/problems/binary-tree-postorder-traversal/) - 后序遍历
- [ ] [226. 翻转二叉树](https://leetcode.cn/problems/invert-binary-tree/) - 树变换
- [ ] [543. 二叉树的直径](https://leetcode.cn/problems/diameter-of-binary-tree/) - 路径长度

### 进阶级 (Medium)
- [ ] [102. 二叉树的层序遍历](https://leetcode.cn/problems/binary-tree-level-order-traversal/) - BFS
- [ ] [103. 二叉树的锯齿形层序遍历](https://leetcode.cn/problems/binary-tree-zigzag-level-order-traversal/) - 变形BFS
- [ ] [105. 从前序与中序遍历序列构造二叉树](https://leetcode.cn/problems/construct-binary-tree-from-preorder-and-inorder-traversal/) - 树构造
- [ ] [106. 从中序与后序遍历序列构造二叉树](https://leetcode.cn/problems/construct-binary-tree-from-inorder-and-postorder-traversal/) - 树构造
- [ ] [113. 路径总和 II](https://leetcode.cn/problems/path-sum-ii/) - 路径枚举
- [ ] [114. 二叉树展开为链表](https://leetcode.cn/problems/flatten-binary-tree-to-linked-list/) - 树变换
- [ ] [116. 填充每个节点的下一个右侧节点指针](https://leetcode.cn/problems/populating-next-right-pointers-in-each-node/) - 层次连接
- [ ] [199. 二叉树的右视图](https://leetcode.cn/problems/binary-tree-right-side-view/) - 视图问题
- [ ] [222. 完全二叉树的节点个数](https://leetcode.cn/problems/count-complete-tree-nodes/) - 节点计数
- [ ] [236. 二叉树的最近公共祖先](https://leetcode.cn/problems/lowest-common-ancestor-of-a-binary-tree/) - 公共祖先
- [ ] [297. 二叉树的序列化与反序列化](https://leetcode.cn/problems/serialize-and-deserialize-binary-tree/) - 序列化

### 挑战级 (Hard)
- [ ] [124. 二叉树中的最大路径和](https://leetcode.cn/problems/binary-tree-maximum-path-sum/) - 路径最值
- [ ] [145. 二叉树的后序遍历](https://leetcode.cn/problems/binary-tree-postorder-traversal/) - 迭代实现
- [ ] [272. 最接近的二叉搜索树值 II](https://leetcode.cn/problems/closest-binary-search-tree-value-ii/) - 复杂查找

## 💡 常见技巧

### Go语言树操作技巧
```go
// 1. 辅助函数
func max(a, b int) int {
    if a > b { return a }
    return b
}

func min(a, b int) int {
    if a < b { return a }
    return b
}

func abs(a int) int {
    if a < 0 { return -a }
    return a
}

// 2. 全局变量技巧（在递归中使用）
func someTreeProblem(root *TreeNode) int {
    result := 0
    
    var dfs func(*TreeNode)
    dfs = func(node *TreeNode) {
        if node == nil {
            return
        }
        // 更新result
        result = max(result, node.Val)
        dfs(node.Left)
        dfs(node.Right)
    }
    
    dfs(root)
    return result
}

// 3. morris遍历（O(1)空间）
func morrisInorder(root *TreeNode) []int {
    var result []int
    current := root
    
    for current != nil {
        if current.Left == nil {
            result = append(result, current.Val)
            current = current.Right
        } else {
            // 找前驱节点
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
- **空指针检查**: 递归前检查节点是否为nil
- **递归深度**: 深树可能导致栈溢出
- **边界条件**: 空树、单节点树的特殊处理
- **返回值**: 明确递归函数的返回意义
- **全局变量**: 多次调用函数时注意重置

## 📊 学习进度
- 完成题目：0 / 25
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **掌握遍历**: 熟练掌握三种DFS和BFS遍历
2. **理解递归**: 树的递归思想是核心
3. **练习构造**: 从遍历结果构造树
4. **熟悉模式**: 路径、深度、构造等常见模式
5. **注意边界**: 空树和叶子节点的处理

## 🔧 常用代码模板

### DFS递归模板
```go
func dfs(root *TreeNode) returnType {
    // 1. 递归出口
    if root == nil {
        return someValue
    }
    
    // 2. 递归处理子树
    leftResult := dfs(root.Left)
    rightResult := dfs(root.Right)
    
    // 3. 处理当前节点
    // 基于左右子树结果计算当前节点的结果
    
    return currentResult
}
```

### BFS层序遍历模板
```go
func levelOrderProcess(root *TreeNode) {
    if root == nil {
        return
    }
    
    queue := []*TreeNode{root}
    
    for len(queue) > 0 {
        size := len(queue)
        
        // 处理当前层
        for i := 0; i < size; i++ {
            node := queue[0]
            queue = queue[1:]
            
            // 处理当前节点
            
            // 添加下一层节点
            if node.Left != nil {
                queue = append(queue, node.Left)
            }
            if node.Right != nil {
                queue = append(queue, node.Right)
            }
        }
    }
}
```
