## 1000-digit Fibonacci number

The Fibonacci sequence is defined by the recurrence relation:

$F_n = F_{n−1} + F_{n−2}$, where $F_1 = 1$ and $F_2 = 1$.
Hence the first $12$ terms will be:

$$
\begin{aligned}
F_{1} &= 1\\
F_{2} &= 1\\
F_{3} &= 2\\
F_{4} &= 3\\
F_{5} &= 5\\
F_{6} &= 8\\
F_{7} &= 13\\
F_{8} &= 21\\
F_{9} &= 34\\
F_{10} &= 55\\
F_{11} &= 89\\
F_{12} &= 144\\
\end{aligned}
$$

The $12$th term, $F_{12}$, is the first term to contain three digits.

What is the index of the first term in the Fibonacci sequence to contain $1000$ digits?

## 第一个有 1000 位的斐波那契数

斐波那契数列的前两项为 $F_1=F_2=1$，从第 3 项开始，每一项都等于前两项之和，即 $F_n=F_{n-1}+F_{n-2}$。

前 12 项依次为

$$1,\ 1,\ 2,\ 3,\ 5,\ 8,\ 13,\ 21,\ 34,\ 55,\ 89,\ 144.$$

第 12 项 $F_{12}=144$ 是数列中第一个三位数。数列中第一个有 1000 位的数是第几项？

## 解题思路

最小的三位数是 $100=10^2$，同理，最小的 1000 位数是 $10^{999}$。我们要找满足 $F_n \ge 10^{999}$ 的最小下标 $n$。

令 $\varphi=(1+\sqrt{5})/2$。由斐波那契数列的通项公式，

$$F_n=\frac{\varphi^n-(-1/\varphi)^n}{\sqrt{5}}.$$

因为 $\varphi>1$，第二项的绝对值小于 $1/\sqrt{5}<0.5$。因此 $\varphi^n/\sqrt{5}$ 四舍五入到最近的整数就得到 $F_n$。

先用 $\varphi^n/\sqrt{5}$ 估算何时达到 $10^{999}$。两边取以 10 为底的对数，指数中的 $n$ 就变成了乘数。

$$n\log_{10}\varphi-\log_{10}\sqrt{5}\ge 999$$

$$n\ge\frac{999+\log_{10}\sqrt{5}}{\log_{10}\varphi}\approx 4781.85927$$

向上取整得到候选下标 $4782$。代回原来的近似式，第 4781 项约为 $6.6134\times10^{998}$，第 4782 项约为 $1.0701\times10^{999}$。两者离分界值都远大于 $0.5$，所以通项公式中省略的部分不会改变判断。用整数递推也能验证这两项分别有 999 位和 1000 位。

## 与逐项递推的比较

逐项递推只使用整数加法，容易理解，也能得到每一项的精确值。本题只求下标，使用对数可以省去 4780 次大整数加法。代价是要检查近似计算的误差，尤其是结果接近整数时。
