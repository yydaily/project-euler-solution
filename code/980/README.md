## The Quaternion Group I

Start with the empty word over x, y and z. A step may insert xx, yy or zz anywhere, replace x by yz, y by zx or z by xy, or swap distinct adjacent letters. A word is neutral if some construction uses an even number of steps.

Set $a_0=88888888$, $a_n=8888a_{n-1}\bmod888888883$ and $b_n=a_n\bmod3$. Translate residues 0, 1 and 2 into x, y and z. Word $c(i)$ uses the 50 residues starting at $b_{50i}$. Let $F(N)$ count ordered pairs $0\le i,j<N$ with neutral concatenation $c(i)c(j)$. Given $F(10)=13$ and $F(100)=1224$, compute $F(10^6)$.

[Project Euler #980](https://projecteuler.net/problem=980)
