## Partisan Nim

Each of two players has an unordered collection of stone heaps. On a turn, either remove a whole heap on your own side or take one stone from a heap on the other side. Whoever takes the final stone wins.

Let $E(N)$ count positions with at most $N$ stones in total where A wins regardless of who starts. For $N=4$ there are nine. With B empty, A may have $(4),(1,3),(2,2),(1,1,2),(3),(2)$. The remaining pairs are $(3)$ versus $(1)$, $(1,2)$ versus $(1)$ and $(2)$ versus $(1,1)$. Find $E(5000)$ modulo $1234567891$.

[Project Euler #939](https://projecteuler.net/problem=939)
