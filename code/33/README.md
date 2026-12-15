## Digit cancelling fractions

The fraction $\frac{49}{98}$ is a curious fraction, as an inexperienced mathematician in attempting to simplify it may incorrectly believe that $\frac{49}{98} = \frac{4}{8}$, which is correct, is obtained by cancelling the $9$s.

We shall consider fractions like, $\frac{30}{50} = \frac{3}{5}$, to be trivial examples.

There are exactly four non-trivial examples of this type of fraction, less than one in value, and containing two digits in the numerator and denominator.

If the product of these four fractions is given in its lowest common terms, find the value of the denominator.

## 消去数字的分数

分数 $\frac{49}{98}$ 很特别。初学者可能会直接删去分子和分母中的两个 9，得到 $\frac{4}{8}$。这种约分方法通常是错的，但这里的结果恰好正确。

像 $\frac{30}{50}=\frac{3}{5}$ 这样删去末尾 0 的情况视为平凡情形，不计入答案。

分子和分母都是两位数、值小于 1 的分数中，恰好有四个非平凡的例子。将这四个分数相乘并约成最简分数，求其分母。

## 解题思路

以 $\frac{49}{98}=\frac48$ 为例，记保留下来的分子为 $a=4$，分母为 $b=8$，删去的公共数字为 $c=9$。原分数与删去数字后的分数相等，交叉相乘就能用整数判断。

$$
\frac{10a+c}{10c+b}=\frac{a}{b}
\quad\Longleftrightarrow\quad
(10a+c)b=(10c+b)a.
$$

原分数大于 0 且小于 1，所以 $1\le a<b\le9$。把上面的等式整理为

$$9a(c-b)=c(b-a).$$

右边为正，左边也必须为正，所以 $c>b$。只需从 1 到 9 中选出三个不同的数字，按从小到大的顺序作为 $a,b,c$，共 $\binom{9}{3}=84$ 组。

### 为什么其他位置可以排除？

- **同删十位或同删个位**。交叉相乘并消去相同的项，都得到 $c(b-a)=0$。因为 $b>a$，只能有 $c=0$，即题目排除的末尾 0。
- **删去分子的十位、分母的个位**。此时 $\frac{10c+a}{10b+c}=\frac{a}{b}$，整理得到 $10b(c-a)=a(c-b)$。由于 $a<b$ 且 $|c-b|<10$，右边的绝对值小于 $10b$，左边却是 $10b$ 的整数倍，只能两边都为 0。这会要求 $c=a=b$，与 $a<b$ 矛盾。

因此，只需考虑示例中删去分子个位和分母十位的情形。

### 四个分数的乘积

$$
\frac{16}{64}\times\frac{19}{95}\times\frac{26}{65}\times\frac{49}{98}
=\frac14\times\frac15\times\frac25\times\frac48
=\frac{1}{100}.
$$

## 与原解法的比较

原解已正确选定了公共数字的位置，并用交叉相乘避免浮点误差。它先枚举 4005 个两位真分数，再判断能否删去数字。新版直接枚举 84 组递增数字，找到匹配后直接将删去公共数字后的分数相乘。代价是需要上面的推导来说明为什么不会漏解。

C++17 使用标准库的 `std::gcd`，Go 使用辗转相除法，Python 使用 `Fraction` 自动约分。程序只输出最简分母 100。
