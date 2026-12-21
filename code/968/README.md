## 5D Summation

For ten bounds indexed in the order $ab,ac,ad,ae,bc,bd,be,cd,ce,de$, let $P$ sum $2^a3^b5^c7^d11^e$ over nonnegative integer exponents whose pairwise sums do not exceed their respective bounds. All bounds equal to 2 give $7120$. Bounds 1 through 10 give $799809376$ modulo $M=10^9+7$.

Set $A_0=1,A_1=7,A_i=(7A_{i-1}+A_{i-2}^2)\bmod M$. Let $Q(n)$ evaluate $P$ on $A_{10n},\ldots,A_{10n+9}$. Find $\sum_{n=0}^{99}Q(n)$ modulo $M$.

[Project Euler #968](https://projecteuler.net/problem=968)
