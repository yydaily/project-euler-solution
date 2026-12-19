## Hypocycloid and Lattice Points

A point on a circle of radius $r$ rolling inside a circle of radius $R$ traces a hypocycloid. Starting on the positive horizontal axis, its coordinates are

$x(t)=(R-r)\cos t+r\cos((R-r)t/r)$,

$y(t)=(R-r)\sin t-r\sin((R-r)t/r)$.

Let $C(R,r)$ consist of the distinct integer coordinate pairs on this curve for which at least one corresponding parameter has both $\sin t$ and $\cos t$ rational. Define $S(R,r)=\sum_{(x,y)\in C(R,r)}(|x|+|y|)$ and $T(N)=\sum_{R=3}^N\sum_{r=1}^{\lfloor(R-1)/2\rfloor}S(R,r)$, using positive integer radii.

For example $C(3,1)=\{(3,0),(-1,2),(-1,0),(-1,-2)\}$, so $S(3,1)=10$. The twelve points of $C(2500,1000)$ are $(2500,0),(500,0),(772,\pm2376),(516,\pm1792),(68,\pm504),(-1356,\pm1088),(-1500,\pm1000)$. The point $(-625,0)$ is excluded because the corresponding sine is irrational.

Given $T(3)=10$, $T(10)=524$, $T(100)=580442$ and $T(1000)=583108600$, find $T(10^6)$.

[Project Euler #450](https://projecteuler.net/problem=450)
