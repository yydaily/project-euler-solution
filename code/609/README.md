## $\pi$ Sequences

For $n\ge1$ let $\pi(n)$ count primes at most $n$. Thus $\pi(6)=3$ and $\pi(100)=25$. A $\pi$ sequence $(u_0,\ldots,u_m)$ contains at least two positive integers and satisfies $u_{i+1}=\pi(u_i)$.

For $u_0=10$ the possibilities are $(10,4)$, $(10,4,2)$ and $(10,4,2,1)$. Let $c(u)$ count nonprime entries, and let $p(n,k)$ count sequences with $u_0\le n$ and $c(u)=k$. Define $P(n)$ as the product of all nonzero $p(n,k)$.

For example, $P(10)=3\cdot8\cdot9\cdot3=648$ and $P(100)=31038676032$. Find $P(10^8)\bmod1000000007$.

[Project Euler #609](https://projecteuler.net/problem=609)
