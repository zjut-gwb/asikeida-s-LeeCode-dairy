https://leetcode.cn/problems/left-and-right-sum-differences/

# 2574. 左右元素和的差值

简单

给你一个下标从 `0` 开始的长度为 `n` 的整数数组 `nums`。

请你构造一个长度为 `n` 的整数数组 `answer`，其中：

```text
answer[i] = |leftSum[i] - rightSum[i]|
```

其中：

- `leftSum[i]` 是数组 `nums` 中下标 `i` 左侧所有元素之和。
- `rightSum[i]` 是数组 `nums` 中下标 `i` 右侧所有元素之和。

返回数组 `answer`。

## 示例 1

输入：`nums = [10,4,8,3]`

输出：`[15,1,11,22]`

解释：

- `leftSum = [0,10,14,22]`
- `rightSum = [15,11,3,0]`
- `answer = [15,1,11,22]`

## 示例 2

输入：`nums = [1]`

输出：`[0]`

解释：

- `leftSum = [0]`
- `rightSum = [0]`
- `answer = [0]`

## 提示

- `1 <= nums.length <= 1000`
- `1 <= nums[i] <= 10^5`
