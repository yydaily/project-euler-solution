## Maximum Length of an Antichain

Let $S(n)$ be the set of positive divisors of an integer $n$. A nonempty subset is an antichain if no two distinct members divide one another.

For example, $S(30)=\{1,2,3,5,6,10,15,30\}$. The set $\{2,5,6\}$ fails because 2 divides 6, but $\{2,3,5\}$ is an antichain.

Let $N(n)$ be the largest possible size of such an antichain. Find $\sum_{n=1}^{10^8}N(n)$.

[Project Euler #386](https://projecteuler.net/problem=386)
