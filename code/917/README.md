## Minimal Path Using Additive Cost

Start with $s_1=102022661$ and set $s_{n+1}=s_n^2\bmod 998388889$. Form an $N\times N$ grid with entries $a_i+b_j$, where $a_i=s_{2i-1}$ and $b_j=s_{2j}$.

Let $A(N)$ be the least sum of visited entries on a path from the top left to the bottom right using right and down steps. Given $A(1)=966774091$, $A(2)=2388327490$ and $A(10)=13389278727$, compute $A(10^7)$.

[Project Euler #917](https://projecteuler.net/problem=917)
