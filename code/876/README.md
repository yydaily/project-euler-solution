## Triplet Tricks

In one move replace any entry of $(a,b,c)$ by twice the sum of the other two minus that entry. Let $f(a,b,c)$ be the fewest moves to obtain a zero, or zero if impossible.

For example $(6,10,35)\to(6,10,-3)\to(8,10,-3)\to(8,0,-3)$ gives $f(6,10,35)=3$, while $f(6,10,36)=0$. Put $F(a,b)=\sum_{c\ge1} f(a,b,c)$. Given $F(6,10)=17$ and $F(36,100)=179$, find $\sum_{k=1}^{18} F(6^k,10^k)$.

[Project Euler #876](https://projecteuler.net/problem=876)
