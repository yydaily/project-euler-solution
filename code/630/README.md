## Crossed Lines

For a set $L$ of distinct infinite lines, let $M(L)$ be its size and $S(L)$ the sum over lines of the number of other lines crossing each one. Three pairwise nonparallel lines give $M=3,S=6$, even if all three pass through one point.

![Two examples](0630_threelines.png)

Start with $S_0=290797$, put $S_{n+1}=S_n^2\bmod50515093$ and $T_n=(S_n\bmod2000)-1000$. Point $k$ is $(T_{2k-1},T_{2k})$ for $k\ge1$. The first three are $(527,144),(-488,732),(-454,-947)$. Let $L_n$ contain every distinct line through any pair of the first $n$ points. We have $M(L_3)=3,S(L_3)=6,M(L_{100})=4948,S(L_{100})=24477690$. Find $S(L_{2500})$.

[Project Euler #630](https://projecteuler.net/problem=630)
