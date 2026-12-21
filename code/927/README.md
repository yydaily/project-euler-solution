## Prime-ary Tree

In a full $k$-ary tree, each node is either a leaf or has exactly $k$ ordered children. Height is the longest root-to-leaf distance in edges. The seven ternary trees of height two are shown below.

![Ternary trees of height two](0927_PrimeTrees.jpg)

Let $t_k(n)$ count such trees of height at most $n$. For heights $0,1,2$, the counts are $1,2,9$ for $k=3$ and $1,2,5$ for $k=2$. Write $S_k$ for all positive divisors of at least one $t_k(n)$.

Let $R(N)$ sum all integers up to $N$ belonging to every $S_p$ for prime $p$. Given $R(20)=18$ and $R(1000)=2089$, find $R(10^7)$.

[Project Euler #927](https://projecteuler.net/problem=927)
