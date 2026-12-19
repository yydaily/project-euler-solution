## Weighted Lattice Paths

A path $P_{a,b}$ goes from $(0,0)$ to $(a,b)$ on a lattice by unit moves right or up. Let $A(P)$ be the area below it. The illustrated path on a $4\times3$ grid has area $6$.

![Area under the path](0638_lattice_area.png)

Let $C(a,b,k)$ sum $k^{A(P)}$ over all such paths. We have $C(2,2,1)=6$, $C(2,2,2)=35$, $C(10,10,1)=184756$, and modulo $1000000007$ the values of $C(15,10,3)$ and $C(10000,10000,4)$ are $880419838$ and $395913804$. Find $\sum_{k=1}^7 C(10^k+k,10^k+k,k)$ modulo $1000000007$.

[Project Euler #638](https://projecteuler.net/problem=638)
