## Jumping Flea

A regular hexagonal table with side length $N$ is tiled with unit equilateral triangles. Starting at its centre, a point-sized flea repeatedly chooses a corner and moves halfway towards it.

![The table for N equal to three](0702_jumping_flea.png)

Let $J(T)$ be the fewest jumps needed to land strictly inside triangle $T$. An edge or vertex does not count. In the diagram for $N=3$, the starred triangle needs three jumps, for example towards F, C and E in order.

Sum $J(T)$ over all upward-pointing triangles in the upper half of the table, shown in black, to obtain $S(N)$. We have $S(3)=42$, $S(5)=126$, $S(123)=167178$ and $S(12345)=3185041956$. Find $S(123456789)$.

[Project Euler #702](https://projecteuler.net/problem=702)
