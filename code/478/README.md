## Mixtures

A mixture of substances A, B and C is specified by a ratio $(a:b:c)$. For example $(2:3:5)$ means 20% A, 30% B and 50% C. You cannot separate components, but can take any amounts of different mixtures and combine them.

For example, taking $10,20,30$ units respectively of $(3:0:2)$, $(3:6:11)$ and $(3:3:4)$ gives component amounts $(6,0,4)+(3,6,11)+(9,9,12)=(18,15,27)$, hence the ratio $(6:5:9)$. These three cannot make $(3:2:1)$ because B is always less abundant than C.

Let $M(n)$ contain every ratio of integers from zero through $n$ with $\gcd(a,b,c)=1$. For instance, $M(2)$ consists of nineteen triples. Grouped by first coordinate, their last two coordinates are

- $a=0$ gives $(0,1),(1,0),(1,1),(1,2),(2,1)$.
- $a=1$ gives all nine ordered pairs from $\{0,1,2\}^2$.
- $a=2$ gives $(0,1),(1,0),(1,1),(1,2),(2,1)$.

Let $E(n)$ count the subsets of $M(n)$ from which a mixture of equal parts can be made. We have $E(1)=103$ and $E(2)=520447$. Modulo $11^8$, $E(10)$ and $E(500)$ give $82608406$ and $13801403$ respectively.

Compute $E(10000000)\bmod 11^8$.

[Project Euler #478](https://projecteuler.net/problem=478)
