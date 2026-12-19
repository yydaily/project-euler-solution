## GCD and Tiling

Cover a board of length $n$ and height $1$ with plain dominoes of size $1\times2$ and unit squares labelled with any decimal digit.

![Available tiles](0440_tiles.png)

Here are some tilings for $n=8$.

![Tilings for length eight](0440_some8.png)

Write $T(n)$ for the number of tilings, so $T(1)=10$ and $T(2)=101$. Define $S(L)=\sum_{a,b,c=1}^L\gcd(T(c^a),T(c^b))$.

Examples include $S(2)=10444$, $S(3)=1292115238446807016106539989$ and $S(4)\bmod987898789=670616280$. Evaluate $S(2000)\bmod987898789$.

[Project Euler #440](https://projecteuler.net/problem=440)
