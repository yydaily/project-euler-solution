## $k$-Markov Numbers

Call a positive integer a $k$-Markov number if it is a coordinate of a positive integer solution to $\sum_{i=1}^k x_i^2=k\prod_{i=1}^k x_i$. For example, $(1,5,13)$ satisfies the equation for $k=3$.

Let $M_k(N)$ sum the distinct such numbers at most $N$, and $S(K,N)=\sum_{k=3}^K M_k(N)$. Given $M_3(1000)=2797$, $M_8(10^8)=131493335$, $S(4,100)=229$ and $S(10,10^8)=2383369980$, compute $S(10^{18},10^{18})$ modulo $1405695061$.

[Project Euler #844](https://projecteuler.net/problem=844)
