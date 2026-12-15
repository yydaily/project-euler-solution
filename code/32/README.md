## Pandigital products

We shall say that an $n$-digit number is pandigital if it makes use of all the digits $1$ to $n$ exactly once; for example, the $5$-digit number, $15234$, is $1$ through $5$ pandigital.

The product $7254$ is unusual, as the identity, $39$ × $186$ = $7254$, containing multiplicand, multiplier, and product is $1$ through $9$ pandigital.

Find the sum of all products whose multiplicand/multiplier/product identity can be written as a $1$ through $9$ pandigital.

HINT: Some products can be obtained in more than one way so be sure to only include it once in your sum.

## 全数字乘积

如果一个 $n$ 位数恰好将 1 到 $n$ 的每个数字都用了一次，就称它为全数字数。例如，15234 恰好用到了 1 到 5 的每个数字。

乘积 7254 很特别。在等式 $39\times186=7254$ 中，把两个因数和乘积的数字放在一起，1 到 9 各出现了一次。

求所有满足这一条件的乘积之和。一个乘积可能由多组因数得到，求和时只能算一次。

## 解题思路

### 为什么乘积一定是四位数？

设两个正整数因数的位数之和为 $s$。它们的乘积至少为 $10^{s-2}$，且小于 $10^s$，因此乘积有 $s-1$ 位或 $s$ 位。

整个等式共有 9 位。如果乘积也有 $s$ 位，总位数就是偶数 $2s$，不可能等于 9。因此 $s+(s-1)=9$，解得 $s=5$，乘积有 4 位。

把较小的因数记作 $a$，另一个记作 $b$。若 $a=1$，乘积和 $b$ 完全相同，数字必然重复。排除这种情况后，只需检查两种组合。

| 因数位数 | $a$ 的范围 | $b$ 的起点 | 示例 |
| --- | --- | ---: | --- |
| 一位数乘四位数 | 2 到 9 | 1000 | $4\times1738=6952$ |
| 两位数乘三位数 | 10 到 99 | 100 | $39\times186=7254$ |

从表中的起点递增枚举 $b$，直到 $ab>9999$。这样两个因数与乘积合起来恰好有 9 位。只要不含 0，且没有数字重复，就一定用遍了 1 到 9。

### 为什么还要对乘积去重？

下面两行各有两种符合条件的分解。

$$
\begin{aligned}
5346 &= 18\times297 = 27\times198 \\
5796 &= 12\times483 = 42\times138
\end{aligned}
$$

把每个符合条件的乘积加入集合，9 个等式最终得到 7 个不同的乘积。

$$4396+5346+5796+6952+7254+7632+7852=45228$$

## 与原解法的比较

原解用乘积小于一百万作为搜索条件。按数学上的范围计算，需要检查 6,984,493 对因数。原 C++ 循环还会在判断 $46341\times46342$ 时超出 32 位有符号整数的范围。

根据位数限制枚举，只需检查 24,821 对因数，也避免了上述溢出。C++ 和 Go 遇到 0 或重复数字就提前返回。Python 将拼接后的数字排序，直接与 123456789 对照。
