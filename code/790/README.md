## Clock Grid

On a square grid of side $50515093$ each clock initially reads 12. Set $S_0=290797$ and $S_t=S_{t-1}^2\bmod50515093$. At step $t\ge1$ take $S_{4t-4},\ldots,S_{4t-1}$. The first pair determines inclusive horizontal bounds and the second pair inclusive vertical bounds, in either order. For instance $(3,9,47,20)$ covers 196 clocks. Advance each covered clock by an hour, wrapping 12 to 1. The sum of readings satisfies $C(0)=30621295449583788$, $C(1)=30613048345941659$, $C(10)=21808930308198471$ and $C(100)=16190667393984172$. Find $C(100000)$.

[Project Euler #790](https://projecteuler.net/problem=790)
