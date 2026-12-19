## Verifying Primes

Let $q$ be a prime and $A\ge B>0$ be coprime integers such that every prime smaller than $q$ divides $AB$. Then $A+B$ is prime if it is below $q^2$, and $A-B$ is prime if it lies strictly between $1$ and $q^2$.

For prime $p$, let $V(p)$ be the smallest possible $A$ in a representation $p=A+B$ or $p=A-B$ satisfying these conditions for some $q$ with $p<q^2$. Examples are $V(2)=1$ from $1+1<2^2$, $V(37)=22$ from $2\cdot11+3\cdot5<7^2$, and $V(151)=165$ from $3\cdot5\cdot11-2\cdot7<13^2$.

Set $S(n)=\sum_{p<n,\ p\text{ prime}}V(p)$. Given $S(10)=10$ and $S(200)=7177$, find $S(3800)$.

[Project Euler #574](https://projecteuler.net/problem=574)
