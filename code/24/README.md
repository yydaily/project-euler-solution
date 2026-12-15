## Lexicographic permutations

A permutation is an ordered arrangement of objects. For example, $3124$ is one possible permutation of the digits $1$, $2$, $3$ and $4$. If all of the permutations are listed numerically or alphabetically, we call it lexicographic order. The lexicographic permutations of $0$, $1$ and $2$ are:

$012$   $021$   $102$   $120$   $201$   $210$

What is the millionth lexicographic permutation of the digits $0$, $1$, $2$, $3$, $4$, $5$, $6$, $7$, $8$ and $9$?

## 字典序排列

把一组对象按某种顺序排成一列，就得到一个排列。例如，$3124$ 是数字 $1$、$2$、$3$、$4$ 的一种排列。从左到右比较两个排列，在第一个不同的位置，数字较小或字母较靠前的排列排在前面。这种顺序叫作字典序。

数字 $0$、$1$、$2$ 的所有排列按字典序依次为 $012$、$021$、$102$、$120$、$201$、$210$。

将数字 $0$ 到 $9$ 各用一次，按字典序列出所有排列。第 $1{,}000{,}000$ 个排列是什么？

## 解题思路

观察上面的例子，首位是 $0$、$1$、$2$ 的排列各有 $2!=2$ 个，而且同一组的排列一定相邻。一般地，还剩 $n$ 个数字时，选定下一位后，剩余的 $n-1$ 个数字共有 $(n-1)!$ 种排法。

把第 $1{,}000{,}000$ 个排列换算成从零开始的下标 $999{,}999$。按首位分组，每组有 $9!=362{,}880$ 个排列。用目标下标除以每组的排列数，得到

$$999{,}999 = 2 \times 362{,}880 + 274{,}239.$$

商为 $2$，说明可以跳过以 $0$ 和 $1$ 开头的两组，首位选 $2$。余数 $274{,}239$ 是目标在这一组内的下标。从有序数字列表中删去 $2$，下一轮每组有 $8!$ 个排列，按同样的方法继续选位即可。

逐个调用 `next_permutation` 需要前进 $999{,}999$ 次。按组定位只需选 $10$ 次数字。每次从列表中删除数字可能需要移动后面的元素，因此对 $n$ 个数字，时间复杂度为 $O(n^2)$，空间复杂度为 $O(n)$。
