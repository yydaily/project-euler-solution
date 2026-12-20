## Circle of Coins

Arrange $n$ coins in a circle. A move flips a block of $k$ consecutive coins. The aim is to reach all heads. Here is a solution for one initial tail (black) when $n=8$ and $k=3$.

![Flipping consecutive triples](0728_coin_circle.jpg)

Let $F(n,k)$ count solvable initial states. For example, $F(3,2)=4$, $F(8,3)=256$, $F(9,3)=128$. Define $S(N)=\sum_{n=1}^N\sum_{k=1}^n F(n,k)$. Given $S(3)=22$, $S(10)=10444$ and $S(1000)\equiv853837042\pmod{1000000007}$, compute $S(10^7)$ modulo the same prime.

[Project Euler #728](https://projecteuler.net/problem=728)
