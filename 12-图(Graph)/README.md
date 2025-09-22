# 图 (Graph) - Go语言实现

## 📝 核心概念
- **基本思想**: 由顶点(Vertex)和边(Edge)组成的数据结构，表示对象间的关系
- **适用场景**: 网络路由、社交网络、依赖关系、地图导航、状态转换
- **时间复杂度**: 遍历O(V+E)，最短路径O(V²)~O((V+E)logV)
- **空间复杂度**: O(V+E)

## 🎯 图的类型

### 1. **有向图 vs 无向图**
- **有向图**: 边有方向，A→B ≠ B→A
- **无向图**: 边无方向，A-B = B-A

### 2. **加权图 vs 无权图**
- **加权图**: 边带权重值
- **无权图**: 所有边权重相等（通常为1）

## 🏗️ 图的表示方法

### 1. **邻接表 (Adjacency List)**
```go
// 无权图的邻接表
type Graph struct {
    vertices int
    adjList  map[int][]int
}

func NewGraph(vertices int) *Graph {
    return &Graph{
        vertices: vertices,
        adjList:  make(map[int][]int),
    }
}

func (g *Graph) AddEdge(u, v int) {
    g.adjList[u] = append(g.adjList[u], v)
    // 如果是无向图，需要添加反向边
    // g.adjList[v] = append(g.adjList[v], u)
}

// 加权图的邻接表
type WeightedGraph struct {
    vertices int
    adjList  map[int][]Edge
}

type Edge struct {
    to     int
    weight int
}

func NewWeightedGraph(vertices int) *WeightedGraph {
    return &WeightedGraph{
        vertices: vertices,
        adjList:  make(map[int][]Edge),
    }
}

func (g *WeightedGraph) AddEdge(from, to, weight int) {
    g.adjList[from] = append(g.adjList[from], Edge{to, weight})
}
```

### 2. **邻接矩阵 (Adjacency Matrix)**
```go
type MatrixGraph struct {
    vertices int
    matrix   [][]int
}

func NewMatrixGraph(vertices int) *MatrixGraph {
    matrix := make([][]int, vertices)
    for i := range matrix {
        matrix[i] = make([]int, vertices)
    }
    return &MatrixGraph{vertices, matrix}
}

func (g *MatrixGraph) AddEdge(u, v, weight int) {
    g.matrix[u][v] = weight
    // 无向图需要添加反向边
    // g.matrix[v][u] = weight
}

func (g *MatrixGraph) HasEdge(u, v int) bool {
    return g.matrix[u][v] != 0
}
```

## 🔑 图遍历算法

### 1. **深度优先搜索 (DFS)**
```go
func (g *Graph) DFS(start int) []int {
    visited := make(map[int]bool)
    var result []int
    
    var dfs func(int)
    dfs = func(vertex int) {
        visited[vertex] = true
        result = append(result, vertex)
        
        for _, neighbor := range g.adjList[vertex] {
            if !visited[neighbor] {
                dfs(neighbor)
            }
        }
    }
    
    dfs(start)
    return result
}

// 迭代版本DFS
func (g *Graph) DFSIterative(start int) []int {
    visited := make(map[int]bool)
    var result []int
    stack := []int{start}
    
    for len(stack) > 0 {
        vertex := stack[len(stack)-1]
        stack = stack[:len(stack)-1]
        
        if !visited[vertex] {
            visited[vertex] = true
            result = append(result, vertex)
            
            // 倒序添加邻居到栈中，保证正序访问
            neighbors := g.adjList[vertex]
            for i := len(neighbors) - 1; i >= 0; i-- {
                if !visited[neighbors[i]] {
                    stack = append(stack, neighbors[i])
                }
            }
        }
    }
    
    return result
}
```

### 2. **广度优先搜索 (BFS)**
```go
func (g *Graph) BFS(start int) []int {
    visited := make(map[int]bool)
    var result []int
    queue := []int{start}
    visited[start] = true
    
    for len(queue) > 0 {
        vertex := queue[0]
        queue = queue[1:]
        result = append(result, vertex)
        
        for _, neighbor := range g.adjList[vertex] {
            if !visited[neighbor] {
                visited[neighbor] = true
                queue = append(queue, neighbor)
            }
        }
    }
    
    return result
}

// BFS求最短路径（无权图）
func (g *Graph) ShortestPath(start, end int) []int {
    if start == end {
        return []int{start}
    }
    
    visited := make(map[int]bool)
    parent := make(map[int]int)
    queue := []int{start}
    visited[start] = true
    
    for len(queue) > 0 {
        vertex := queue[0]
        queue = queue[1:]
        
        for _, neighbor := range g.adjList[vertex] {
            if !visited[neighbor] {
                visited[neighbor] = true
                parent[neighbor] = vertex
                queue = append(queue, neighbor)
                
                if neighbor == end {
                    // 重构路径
                    path := []int{}
                    current := end
                    for current != start {
                        path = append([]int{current}, path...)
                        current = parent[current]
                    }
                    path = append([]int{start}, path...)
                    return path
                }
            }
        }
    }
    
    return nil // 无路径
}
```

## 🔑 高级图算法

### 1. **拓扑排序**
```go
func (g *Graph) TopologicalSort() []int {
    inDegree := make(map[int]int)
    
    // 计算所有节点的入度
    for vertex := range g.adjList {
        if _, exists := inDegree[vertex]; !exists {
            inDegree[vertex] = 0
        }
        for _, neighbor := range g.adjList[vertex] {
            inDegree[neighbor]++
        }
    }
    
    // 找到所有入度为0的节点
    var queue []int
    for vertex, degree := range inDegree {
        if degree == 0 {
            queue = append(queue, vertex)
        }
    }
    
    var result []int
    
    for len(queue) > 0 {
        vertex := queue[0]
        queue = queue[1:]
        result = append(result, vertex)
        
        // 移除该节点，更新邻居的入度
        for _, neighbor := range g.adjList[vertex] {
            inDegree[neighbor]--
            if inDegree[neighbor] == 0 {
                queue = append(queue, neighbor)
            }
        }
    }
    
    // 检查是否有环
    if len(result) != len(inDegree) {
        return nil // 图中有环
    }
    
    return result
}
```

### 2. **检测环**
```go
// 有向图环检测（DFS + 颜色标记）
func (g *Graph) HasCycle() bool {
    color := make(map[int]int) // 0:白色(未访问), 1:灰色(访问中), 2:黑色(已完成)
    
    var dfs func(int) bool
    dfs = func(vertex int) bool {
        color[vertex] = 1 // 标记为访问中
        
        for _, neighbor := range g.adjList[vertex] {
            if color[neighbor] == 1 {
                return true // 发现后向边，有环
            }
            if color[neighbor] == 0 && dfs(neighbor) {
                return true
            }
        }
        
        color[vertex] = 2 // 标记为已完成
        return false
    }
    
    for vertex := range g.adjList {
        if color[vertex] == 0 {
            if dfs(vertex) {
                return true
            }
        }
    }
    
    return false
}

// 无向图环检测（DFS）
func (g *Graph) HasCycleUndirected() bool {
    visited := make(map[int]bool)
    
    var dfs func(int, int) bool
    dfs = func(vertex, parent int) bool {
        visited[vertex] = true
        
        for _, neighbor := range g.adjList[vertex] {
            if !visited[neighbor] {
                if dfs(neighbor, vertex) {
                    return true
                }
            } else if neighbor != parent {
                return true // 发现环
            }
        }
        
        return false
    }
    
    for vertex := range g.adjList {
        if !visited[vertex] {
            if dfs(vertex, -1) {
                return true
            }
        }
    }
    
    return false
}
```

### 3. **最短路径算法**

#### Dijkstra算法
```go
import "container/heap"

func (g *WeightedGraph) Dijkstra(start int) map[int]int {
    dist := make(map[int]int)
    visited := make(map[int]bool)
    
    // 初始化距离
    for vertex := range g.adjList {
        dist[vertex] = math.MaxInt32
    }
    dist[start] = 0
    
    // 优先队列
    pq := &PriorityQueue{}
    heap.Init(pq)
    heap.Push(pq, &Item{vertex: start, priority: 0})
    
    for pq.Len() > 0 {
        current := heap.Pop(pq).(*Item)
        vertex := current.vertex
        
        if visited[vertex] {
            continue
        }
        visited[vertex] = true
        
        for _, edge := range g.adjList[vertex] {
            neighbor := edge.to
            weight := edge.weight
            
            if !visited[neighbor] {
                newDist := dist[vertex] + weight
                if newDist < dist[neighbor] {
                    dist[neighbor] = newDist
                    heap.Push(pq, &Item{vertex: neighbor, priority: newDist})
                }
            }
        }
    }
    
    return dist
}

type Item struct {
    vertex   int
    priority int
}

type PriorityQueue []*Item

func (pq PriorityQueue) Len() int { return len(pq) }
func (pq PriorityQueue) Less(i, j int) bool { return pq[i].priority < pq[j].priority }
func (pq PriorityQueue) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i] }

func (pq *PriorityQueue) Push(x interface{}) {
    *pq = append(*pq, x.(*Item))
}

func (pq *PriorityQueue) Pop() interface{} {
    old := *pq
    n := len(old)
    item := old[n-1]
    *pq = old[0 : n-1]
    return item
}
```

## 📚 推荐题目

### 入门级 (Easy)
- [ ] [997. 找到小镇的法官](https://leetcode.cn/problems/find-the-town-judge/) - 图的基本概念
- [ ] [1971. 寻找图中是否存在路径](https://leetcode.cn/problems/find-if-path-exists-in-graph/) - 图遍历

### 进阶级 (Medium)
- [ ] [200. 岛屿数量](https://leetcode.cn/problems/number-of-islands/) - DFS/BFS经典题
- [ ] [207. 课程表](https://leetcode.cn/problems/course-schedule/) - 拓扑排序
- [ ] [210. 课程表 II](https://leetcode.cn/problems/course-schedule-ii/) - 拓扑排序
- [ ] [399. 除法求值](https://leetcode.cn/problems/evaluate-division/) - 加权图+DFS
- [ ] [684. 冗余连接](https://leetcode.cn/problems/redundant-connection/) - 并查集
- [ ] [695. 岛屿的最大面积](https://leetcode.cn/problems/max-area-of-island/) - DFS变种
- [ ] [733. 图像渲染](https://leetcode.cn/problems/flood-fill/) - 图像处理DFS
- [ ] [785. 判断二分图](https://leetcode.cn/problems/is-graph-bipartite/) - 图着色
- [ ] [994. 腐烂的橘子](https://leetcode.cn/problems/rotting-oranges/) - 多源BFS
- [ ] [1129. 颜色交替的最短路径](https://leetcode.cn/problems/shortest-path-with-alternating-colors/) - 状态图BFS

### 挑战级 (Hard)
- [ ] [126. 单词接龙 II](https://leetcode.cn/problems/word-ladder-ii/) - BFS+DFS
- [ ] [127. 单词接龙](https://leetcode.cn/problems/word-ladder/) - BFS最短路径
- [ ] [743. 网络延迟时间](https://leetcode.cn/problems/network-delay-time/) - Dijkstra算法
- [ ] [787. K 站中转内最便宜的航班](https://leetcode.cn/problems/cheapest-flights-within-k-stops/) - 有限制的最短路径
- [ ] [815. 公交路线](https://leetcode.cn/problems/bus-routes/) - 复杂图建模
- [ ] [1192. 查找集群内的「关键连接」](https://leetcode.cn/problems/critical-connections-in-a-network/) - Tarjan算法

## ⚠️ 常见陷阱
- **图的表示**: 选择合适的表示方法（邻接表 vs 邻接矩阵）
- **有向 vs 无向**: 注意边的方向性
- **环的处理**: 遍历时防止无限循环
- **连通性检查**: 并非所有节点都连通
- **权重处理**: 负权重边的特殊处理

## 📊 学习进度
- 完成题目：0 / 16
- 掌握程度：□ 初学 □ 理解 □ 熟练 □ 精通

## 🎯 学习建议
1. **掌握基本遍历**: DFS和BFS是图算法基础
2. **理解应用场景**: 不同问题选择不同的图算法
3. **熟练建图**: 从问题描述中抽象出图结构
4. **注意复杂度**: 图算法的时空复杂度分析
5. **练习变种**: 多源、有限制、带权重等变种问题

## 🔧 图算法通用模板

### DFS模板
```go
func graphDFS(graph map[int][]int, start int) {
    visited := make(map[int]bool)
    
    var dfs func(int)
    dfs = func(vertex int) {
        visited[vertex] = true
        // 处理当前节点
        
        for _, neighbor := range graph[vertex] {
            if !visited[neighbor] {
                dfs(neighbor)
            }
        }
    }
    
    dfs(start)
}
```

### BFS模板
```go
func graphBFS(graph map[int][]int, start int) {
    visited := make(map[int]bool)
    queue := []int{start}
    visited[start] = true
    
    for len(queue) > 0 {
        vertex := queue[0]
        queue = queue[1:]
        // 处理当前节点
        
        for _, neighbor := range graph[vertex] {
            if !visited[neighbor] {
                visited[neighbor] = true
                queue = append(queue, neighbor)
            }
        }
    }
}
```
