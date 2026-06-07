https://leetcode.cn/problems/range-sum-query-immutable/

# 303. 区域和检索 - 数组不可变

简单

给定一个整数数组 `nums`，处理以下类型的多个查询：

计算索引 `left` 和 `right`（包含 `left` 和 `right`）之间的 `nums` 元素的和，其中 `left <= right`。

实现 `NumArray` 类：

- `NumArray(int[] nums)` 使用数组 `nums` 初始化对象
- `int sumRange(int left, int right)` 返回数组 `nums` 中索引 `left` 和 `right` 之间的元素和，包含 `left` 和 `right`

## 示例

输入：

```text
["NumArray", "sumRange", "sumRange", "sumRange"]
[[[-2, 0, 3, -5, 2, -1]], [0, 2], [2, 5], [0, 5]]
```

输出：

```text
[null, 1, -1, -3]
```

解释：

```text
NumArray numArray = new NumArray([-2, 0, 3, -5, 2, -1]);
numArray.sumRange(0, 2); // return 1, sum([-2, 0, 3]) = 1
numArray.sumRange(2, 5); // return -1, sum([3, -5, 2, -1]) = -1
numArray.sumRange(0, 5); // return -3, sum([-2, 0, 3, -5, 2, -1]) = -3
```

## 提示

- `1 <= nums.length <= 10^4`
- `-10^5 <= nums[i] <= 10^5`
- `0 <= left <= right < nums.length`
- 最多调用 `10^4` 次 `sumRange` 方法
