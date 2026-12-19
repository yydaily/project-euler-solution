## Tricoloured Coin Fountains

A fountain has a gapless bottom row of coins and every coin above it touches exactly two coins in the row below. Let $f(n)$ count the shapes with $n$ coins. There are $f(4)=3$ and $f(10)=78$.

![Four-coin fountains](0519_coin_fountain.png)

Let $T(n)$ count all colourings of all such shapes using three available colours, with touching coins always different. The diagram shows the colourings of one four-coin shape.

![Colourings](0519_tricolored_coin_fountain.png)

Given $T(4)=48$ and $T(10)=17760$, find the last nine digits of $T(20000)$.

[Project Euler #519](https://projecteuler.net/problem=519)
