/**
 * LeetCode 题目模板 - Go语言版本
 * 题目编号：53
 * 题目名称：最大子数组和
 * 题目链接：https://leetcode.cn/problems/maximum-subarray/
 * 难度：Easy
 * 标签：数组、分治、动态规划
 * 
 * 题目描述：
 * 给你一个整数数组 nums ，请你找出一个具有最大和的连续子数组（子数组最少包含一个元素），返回其最大和。
 * 子数组是数组中的一个连续部分。
 * 
 * 示例 1：
 * 输入：nums = [-2,1,-3,4,-1,2,1,-5,4]
 * 输出：6
 * 解释：连续子数组 [4,-1,2,1] 的和最大，为 6 。
 * 
 * 示例 2：
 * 输入：nums = [1]
 * 输出：1
 * 
 * 示例 3：
 * 输入：nums = [5,4,-1,7,8]
 * 输出：23
 */

package main

import (
	"fmt"
	"math"
)

/**
 * 解题思路：Kadane's Algorithm (贪心/动态规划)
 * 1. 维护两个变量：当前子数组和(currentSum)和最大子数组和(maxSum)
 * 2. 遍历数组，对于每个元素，决定是加入当前子数组还是重新开始
 * 3. 如果当前和加上新元素比新元素本身大，则继续；否则从新元素开始
 * 4. 每次都更新最大和
 * 
 * 时间复杂度：O(n)
 * 空间复杂度：O(1)
 */
func maxSubArray(nums []int) int {
    if len(nums) == 0 {
        return 0
    }
    
    maxSum := nums[0]     // 全局最大和
    currentSum := nums[0] // 当前子数组和
    
    for i := 1; i < len(nums); i++ {
        // 选择：继续之前的子数组 或 重新开始
        currentSum = max(nums[i], currentSum+nums[i])
        
        // 更新全局最大值
        maxSum = max(maxSum, currentSum)
    }
    
    return maxSum
}

// 动态规划解法（更清晰的理解）
func maxSubArrayDP(nums []int) int {
    if len(nums) == 0 {
        return 0
    }
    
    n := len(nums)
    // dp[i] 表示以 nums[i] 结尾的最大子数组和
    dp := make([]int, n)
    dp[0] = nums[0]
    maxSum := nums[0]
    
    for i := 1; i < n; i++ {
        // 状态转移方程：dp[i] = max(nums[i], dp[i-1] + nums[i])
        dp[i] = max(nums[i], dp[i-1]+nums[i])
        maxSum = max(maxSum, dp[i])
    }
    
    return maxSum
}

// 分治算法解法（面试可能问到）
func maxSubArrayDivideConquer(nums []int) int {
    if len(nums) == 0 {
        return 0
    }
    return maxSubHelper(nums, 0, len(nums)-1)
}

func maxSubHelper(nums []int, left, right int) int {
    if left == right {
        return nums[left]
    }
    
    mid := left + (right-left)/2
    
    // 递归求左半部分最大子数组和
    leftMax := maxSubHelper(nums, left, mid)
    
    // 递归求右半部分最大子数组和
    rightMax := maxSubHelper(nums, mid+1, right)
    
    // 求跨越中点的最大子数组和
    crossMax := maxCrossingSum(nums, left, mid, right)
    
    return max(max(leftMax, rightMax), crossMax)
}

func maxCrossingSum(nums []int, left, mid, right int) int {
    // 从中点向左扫描
    leftSum := math.MinInt32
    sum := 0
    for i := mid; i >= left; i-- {
        sum += nums[i]
        if sum > leftSum {
            leftSum = sum
        }
    }
    
    // 从中点+1向右扫描
    rightSum := math.MinInt32
    sum = 0
    for i := mid + 1; i <= right; i++ {
        sum += nums[i]
        if sum > rightSum {
            rightSum = sum
        }
    }
    
    return leftSum + rightSum
}

// 如果需要返回最大子数组的起始和结束位置
func maxSubArrayWithIndices(nums []int) (int, int, int) {
    if len(nums) == 0 {
        return 0, -1, -1
    }
    
    maxSum := nums[0]
    currentSum := nums[0]
    start := 0      // 最大子数组的开始位置
    end := 0        // 最大子数组的结束位置
    tempStart := 0  // 临时开始位置
    
    for i := 1; i < len(nums); i++ {
        if currentSum < 0 {
            // 重新开始
            currentSum = nums[i]
            tempStart = i
        } else {
            // 继续之前的子数组
            currentSum += nums[i]
        }
        
        // 更新最大值和位置
        if currentSum > maxSum {
            maxSum = currentSum
            start = tempStart
            end = i
        }
    }
    
    return maxSum, start, end
}

// 处理全为负数的情况（找最大的单个元素）
func maxSubArrayAllNegative(nums []int) int {
    if len(nums) == 0 {
        return 0
    }
    
    maxVal := nums[0]
    for _, num := range nums {
        if num > maxVal {
            maxVal = num
        }
    }
    return maxVal
}

// 辅助函数：求最大值
func max(a, b int) int {
    if a > b {
        return a
    }
    return b
}

// 测试用例
func testMaxSubArray() {
    // 测试用例1
    nums1 := []int{-2, 1, -3, 4, -1, 2, 1, -5, 4}
    result1 := maxSubArray(nums1)
    expected1 := 6
    if result1 != expected1 {
        fmt.Printf("测试用例1失败: 期望 %d, 实际 %d\n", expected1, result1)
        return
    }
    
    // 测试用例2：单个元素
    nums2 := []int{1}
    result2 := maxSubArray(nums2)
    expected2 := 1
    if result2 != expected2 {
        fmt.Printf("测试用例2失败: 期望 %d, 实际 %d\n", expected2, result2)
        return
    }
    
    // 测试用例3：所有正数
    nums3 := []int{5, 4, -1, 7, 8}
    result3 := maxSubArray(nums3)
    expected3 := 23
    if result3 != expected3 {
        fmt.Printf("测试用例3失败: 期望 %d, 实际 %d\n", expected3, result3)
        return
    }
    
    // 测试用例4：所有负数
    nums4 := []int{-3, -2, -1, -5}
    result4 := maxSubArray(nums4)
    expected4 := -1
    if result4 != expected4 {
        fmt.Printf("测试用例4失败: 期望 %d, 实际 %d\n", expected4, result4)
        return
    }
    
    // 测试用例5：混合正负数
    nums5 := []int{-2, -3, 4, -1, -2, 1, 5, -3}
    result5 := maxSubArray(nums5)
    expected5 := 7 // [4, -1, -2, 1, 5]
    if result5 != expected5 {
        fmt.Printf("测试用例5失败: 期望 %d, 实际 %d\n", expected5, result5)
        return
    }
    
    fmt.Println("所有测试用例通过！✅")
    
    // 额外测试：对比不同算法
    fmt.Println("\n=== 算法对比 ===")
    testNums := []int{-2, 1, -3, 4, -1, 2, 1, -5, 4}
    
    result_greedy := maxSubArray(testNums)
    result_dp := maxSubArrayDP(testNums)
    result_dc := maxSubArrayDivideConquer(testNums)
    
    fmt.Printf("贪心算法结果: %d\n", result_greedy)
    fmt.Printf("动态规划结果: %d\n", result_dp)
    fmt.Printf("分治算法结果: %d\n", result_dc)
    
    // 测试带索引的版本
    maxSum, start, end := maxSubArrayWithIndices(testNums)
    fmt.Printf("最大子数组和: %d, 位置: [%d, %d]\n", maxSum, start, end)
    fmt.Printf("子数组内容: %v\n", testNums[start:end+1])
}

func main() {
    testMaxSubArray()
}
