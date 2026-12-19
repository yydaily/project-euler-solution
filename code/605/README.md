## Pairwise Coin-Tossing Game

In an $n$-player game, rounds cycle through the pairs $(1,2),(2,3),\ldots,(n,1)$ and then repeat. In round $r$, players $((r-1)\bmod n)+1$ and $(r\bmod n)+1$ compete. A fair coin independently decides the winner of each round. A player who wins two consecutive rounds wins the game.

Write $P_n(k)$ for the probability that player $k$ wins, as a reduced fraction. For example, $P_3(1)=12/49$ and $P_6(2)=368/1323$. Let $M_n(k)$ be the product of its numerator and denominator, so $M_3(1)=588$ and $M_6(2)=486864$.

Find the last eight digits of $M_{10^8+7}(10^4+7)$.

[Project Euler #605](https://projecteuler.net/problem=605)
