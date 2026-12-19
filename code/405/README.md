## A Rectangular Tiling

Start with a rectangle twice as long as it is wide. The initial tiling $T(0)$ is a single tile. Replace every tile at each step by four half-scale rectangles, following the pattern below in the tile's own orientation.

![The four replacement rectangles](0405_tile1.png)

![Tilings from step zero to step five](0405_tile2.gif)

Let $f(n)$ count points where four tiles of $T(n)$ meet. Given $f(1)=0$, $f(4)=82$ and $f(10^9)\bmod17^7=126897180$, find $f(10^k)\bmod17^7$ for $k=10^{18}$.

[Project Euler #405](https://projecteuler.net/problem=405)
