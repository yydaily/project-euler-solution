## Magic Bracelets

A bracelet is a cycle of at least three distinct positive labels. A label may be $1$, $2$, $p^k$ or $2p^k$ for an odd prime $p$ and positive $k$. Every adjacent pair must have product $x^2+1$ for an integer $x$.

![A five-bead bracelet of potency 155](0846_diagram.jpg)

The potency is the sum of all labels. Count rotations and reflections only once and sum the potencies over bracelets with labels at most $N$ to get $F(N)$. The example has potency 155. Given $F(20)=258$ and $F(100)=538768$, compute $F(10^6)$.

[Project Euler #846](https://projecteuler.net/problem=846)
