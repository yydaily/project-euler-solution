## Quadratic primes

Euler discovered the remarkable quadratic formula:

$$
n^2+n+41
$$

It turns out that the formula will produce $40$ primes for the consecutive integer values $0\le n\le 39$. However, when $n=40,40^2+40+41=40(40+1)+41$ is divisible by $41$, and certainly when $n=41,41^2+41+41$ is clearly divisible by $41$.

The incredible formula $n^2-79n+1601$ was discovered, which produces $80$ primes for the consecutive values $0\le n\le 79$. The product of the coefficients, $−79$ and $1601$, is $−126479$.

Considering quadratics of the form:

$n^2+an+b$, where $|a|\lt 1000$ and $|b| \le 1000$

where $|n|$ is the modulus/absolute value of $n$
e.g. $|11|=11$ and $|-4| = 4$


Find the product of the coefficients, $a$ and $b$, for the quadratic expression that produces the maximum number of primes for consecutive values of $n$, starting with $n=0$.

## 产生连续质数的二次式

欧拉发现，二次式 $n^2+n+41$ 在 $n$ 从 0 到 39 时连续产生 40 个质数。当 $n=40$ 时，$40^2+40+41=41^2$，可以被 41 整除。当 $n=41$ 时，结果也可以被 41 整除。

另一个二次式 $n^2-79n+1601$ 在 $n$ 从 0 到 79 时连续产生 80 个质数。系数 $-79$ 和 $1601$ 的乘积为 $-126479$。

考虑二次式 $f(n)=n^2+an+b$，其中整数系数满足 $|a|<1000$、$|b|\le 1000$。竖线表示绝对值，例如 $|11|=11$、$|-4|=4$。

从 $n=0$ 开始依次代入连续整数，直到第一次得到非质数。找出能连续产生最多个质数的二次式，求其系数的乘积 $ab$。

## 解题思路

题目给出的 $n^2+n+41$ 满足系数限制，已经能连续产生 40 个质数。因此，最优解的前两项一定都是质数。利用这两项就能确定系数。

- 第一项 $f(0)=b$，所以只需考虑不超过 1000 的质数 $b$。
- 令第二项 $f(1)=q$，则 $q=1+a+b\le 2000$，且 $a=q-b-1$。

先列出不超过 2000 的质数。固定 $b$ 后，从小到大枚举质数 $q$。由于 $q\ge 2$ 且 $b\le 1000$，算出的 $a$ 至少为 $-999$。一旦 $a\ge 1000$，后面的 $q$ 只会让 $a$ 更大，可以结束内层循环。

例如，选取 $b=971$ 和 $q=911$，就得到 $a=911-971-1=-61$。前两项已经确定为质数，从 $n=2$ 继续检查即可。这个二次式在 $n=0$ 到 $70$ 时连续产生 71 个质数，而

$$f(71)=71^2-61\times71+971=1681=41^2.$$

第一次得到非质数时，下标 $n$ 恰好等于此前连续产生的质数个数，因为计数从 $n=0$ 开始。遍历所有候选后，这一组的长度最长，所求乘积为 $-61\times971=-59231$。

## 与原解法的比较

原解已利用 $f(0)=b$ 筛选质数，但对每个 $b$ 仍会尝试全部 1999 个 $a$。再利用 $f(1)$ 后，需要检查的系数组合从 335832 组减少到 38768 组。原解为快速查询预先筛到一千万，新解只保存 303 个候选质数，后续的多项式值用试除法判断，检查到平方根即可。

原解的筛表没有标记 0 和 1，导致它们被当作质数。例如 $n^2-2n+2$ 的前两项是 2 和 1，连续质数只有一个。新解明确排除所有小于 2 的值，并直接用第一个非质数的下标计数，修正了原解返回 $n-1$ 时少算一项的问题。
