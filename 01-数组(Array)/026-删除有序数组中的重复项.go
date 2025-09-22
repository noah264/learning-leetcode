/**
 * LeetCode 题目模板 - Go语言版本
 * 题目编号：26
 * 题目名称：删除有序数组中的重复项
 * 题目链接：https://leetcode.cn/problems/remove-duplicates-from-sorted-array/
 * 难度：Easy
 * 标签：数组、双指针
 * 
 * 题目描述：
 * 给你一个升序排列的数组 nums ，请你原地删除重复出现的元素，使每个元素只出现一次 ，返回删除后数组的新长度。
 * 不要使用额外的数组空间，你必须在原地修改输入数组并在使用 O(1) 额外空间的条件下完成。
 * 
 * 示例 1：
 * 输入：nums = [1,1,2]
 * 输出：2, nums = [1,2,_]
 * 解释：函数应该返回新的长度 2 ，并且原数组 nums 的前两个元素被修改为 1, 2 。不需要考虑数组中超出新长度后面的元素。
 * 
 * 示例 2：
 * 输入：nums = [0,0,1,1,1,2,2,3,3,4]
 * 输出：5, nums = [0,1,2,3,4,_,_,_,_,_]
 */

package main

import (
	"fmt"
)

/**
 * 解题思路：
 * 1. 使用双指针技术：慢指针slow和快指针fast
 * 2. slow指向下一个不重复元素应该放置的位置
 * 3. fast用于遍历数组寻找不重复的元素
 * 4. 当nums[fast] != nums[slow]时，将nums[fast]复制到nums[slow+1]
 * 
 * 时间复杂度：O(n)
 * 空间复杂度：O(1)
 */
func removeDuplicates(nums []int) int {
    
}

// 另一种写法：更直观的双指针
func removeDuplicates2(nums []int) int {
    
}

// 测试用例
func testRemoveDuplicates() {
    // 测试用例1
    nums1 := []int{1, 1, 2}
    result1 := removeDuplicates(nums1)
    expected1 := 2
    expectedNums1 := []int{1, 2}
    if result1 != expected1 || !equalPrefix(nums1, expectedNums1, result1) {
        fmt.Printf("测试用例1失败: 期望长度 %d 和数组 %v, 实际长度 %d 和数组前缀 %v\n", 
                   expected1, expectedNums1, result1, nums1[:result1])
        return
    }
    
    // 测试用例2
    nums2 := []int{0, 0, 1, 1, 1, 2, 2, 3, 3, 4}
    result2 := removeDuplicates(nums2)
    expected2 := 5
    expectedNums2 := []int{0, 1, 2, 3, 4}
    if result2 != expected2 || !equalPrefix(nums2, expectedNums2, result2) {
        fmt.Printf("测试用例2失败: 期望长度 %d 和数组 %v, 实际长度 %d 和数组前缀 %v\n", 
                   expected2, expectedNums2, result2, nums2[:result2])
        return
    }
    
    // 测试用例3：空数组
    nums3 := []int{}
    result3 := removeDuplicates(nums3)
    expected3 := 0
    if result3 != expected3 {
        fmt.Printf("测试用例3失败: 期望 %d, 实际 %d\n", expected3, result3)
        return
    }
    
    // 测试用例4：单个元素
    nums4 := []int{1}
    result4 := removeDuplicates(nums4)
    expected4 := 1
    expectedNums4 := []int{1}
    if result4 != expected4 || !equalPrefix(nums4, expectedNums4, result4) {
        fmt.Printf("测试用例4失败: 期望长度 %d 和数组 %v, 实际长度 %d 和数组前缀 %v\n", 
                   expected4, expectedNums4, result4, nums4[:result4])
        return
    }
    
    fmt.Println("所有测试用例通过！✅")
}

// 辅助函数：比较数组的前n个元素是否相等
func equalPrefix(a, b []int, n int) bool {
    if len(a) < n || len(b) < n {
        return false
    }
    for i := 0; i < n; i++ {
        if a[i] != b[i] {
            return false
        }
    }
    return true
}

func main() {
    testRemoveDuplicates()
}
