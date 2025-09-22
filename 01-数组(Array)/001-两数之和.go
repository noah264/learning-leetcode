/**
 * LeetCode 题目模板 - Go语言版本
 * 题目编号：1
 * 题目名称：两数之和
 * 题目链接：https://leetcode.cn/problems/two-sum/
 * 难度：Easy
 * 标签：数组、哈希表
 *
 * 题目描述：
 * 给定一个整数数组 nums 和一个整数目标值 target，请你在该数组中找出 和为目标值 target 的那 两个 整数，并返回它们的数组下标。
 * 你可以假设每种输入只会对应一个答案。但是，数组中同一个元素在答案里不能重复出现。
 * 你可以按任意顺序返回答案。
 *
 * 示例 1：
 * 输入：nums = [2,7,11,15], target = 9
 * 输出：[0,1]
 * 解释：因为 nums[0] + nums[1] == 9 ，返回 [0, 1] 。
 *
 * 示例 2：
 * 输入：nums = [3,2,4], target = 6
 * 输出：[1,2]
 */

package main

import (
	"fmt"
)

/**
 * 解题思路：
 * 1. 使用哈希表存储已遍历的数字及其索引
 * 2. 对于当前数字，计算target与其的差值
 * 3. 在哈希表中查找这个差值，如果存在则找到答案
 * 4. 如果不存在，将当前数字和索引加入哈希表
 * nums1 := []int{2, 7, 11, 15}
 * 时间复杂度：O(n)
 * 空间复杂度：O(n)
 */
func twoSum(nums []int, target int) []int {
	temp := make(map[int]int)

	for k, v := range nums {
		t := target - v //补数
		if val, ok := temp[t]; ok {
			return []int{val, k}
		}
		temp[v] = k
	}
	return nil
}

// 暴力解法（时间复杂度O(n²)）
func twoSumBruteForce(nums []int, target int) []int {
	return nil
}

// 测试用例
func testTwoSum() {
	// 测试用例1
	nums1 := []int{2, 7, 11, 15}
	target1 := 9
	result1 := twoSum(nums1, target1)
	expected1 := []int{0, 1}
	if !equal(result1, expected1) {
		fmt.Printf("测试用例1失败: 期望 %v, 实际 %v\n", expected1, result1)
		return
	}

	// 测试用例2
	nums2 := []int{3, 2, 4}
	target2 := 6
	result2 := twoSum(nums2, target2)
	expected2 := []int{1, 2}
	if !equal(result2, expected2) {
		fmt.Printf("测试用例2失败: 期望 %v, 实际 %v\n", expected2, result2)
		return
	}

	// 测试用例3
	nums3 := []int{3, 3}
	target3 := 6
	result3 := twoSum(nums3, target3)
	expected3 := []int{0, 1}
	if !equal(result3, expected3) {
		fmt.Printf("测试用例3失败: 期望 %v, 实际 %v\n", expected3, result3)
		return
	}

	fmt.Println("所有测试用例通过！✅")
}

// 辅助函数：比较两个切片是否相等
func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func main() {
	testTwoSum()
}
