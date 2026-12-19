## Incomplete Words II

A word is a finite sequence of letters from an alphabet $\Sigma$. It is incomplete if it omits at least one letter. For $\Sigma=\{a,b,c\}$, the empty word, $ab$ and $abab$ are incomplete, while $abac$ is complete.

Let $I(\alpha,n)$ count incomplete words of length at most $n$ over $\alpha$ letters. For example $I(3,0)=1$, $I(3,2)=13$ and $I(3,4)=79$.

Define $S(k,n)=\sum_{\alpha=1}^k I(\alpha,n)$. We have $S(4,4)=406$, $S(8,8)=27902680$ and $S(10,100)\equiv983602076\pmod{1000000007}$. Find $S(10^7,10^{12})$ modulo $1000000007$.

[Project Euler #658](https://projecteuler.net/problem=658)
