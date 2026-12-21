## Distinct Rows and Columns

The complexity of an $n\times n$ binary matrix counts distinct vectors in the union of its rows and columns. For instance rows 101, 000, 101 yield complexity 2, while rows 000, 000, 111 yield 3. Let $c(n,k)$ minimize complexity over matrices with exactly $k$ ones and $C(n)=\sum_{k=0}^{n^2}c(n,k)$. Given $C(2)=8$, $C(5)=64$, $C(10)=274$ and $C(20)=1150$, compute $C(10000)$.

[Project Euler #782](https://projecteuler.net/problem=782)
