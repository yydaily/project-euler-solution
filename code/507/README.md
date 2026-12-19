## Shortest Lattice Vector

Let $t_0=t_1=0$, $t_2=1$ and $t_i=t_{i-1}+t_{i-2}+t_{i-3}$ for $i\ge3$. Set $r_i=t_i\bmod10^7$. For each $n$ write $s_j=r_{12n-12+j}$ and define

$V_n=(s_1-s_2,s_3+s_4,s_5s_6)$ and $W_n=(s_7-s_8,s_9+s_{10},s_{11}s_{12})$.

Minimize the sum of absolute coordinates of $kV_n+lW_n$ over integer pairs $(k,l)\ne(0,0)$ and call it $S(n)$. The first pair is $(-1,3,28)$ and $(-11,125,40826)$. Given $S(1)=32$ and $\sum_{n=1}^{10}S(n)=130762273722$, compute $\sum_{n=1}^{20000000}S(n)$.

[Project Euler #507](https://projecteuler.net/problem=507)
