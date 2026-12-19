## Flipping Game

Two players take turns on an $N\times N$ board. Each cell holds a disk with one white face and one black face. Initially every disk is white. A move reverses every disk in one rectangle, subject to these rules.

- The top right disk must be white before the move.
- The width must be a square, such as $1,4,9,16,\ldots$.
- The height must be a triangular number $k(k+1)/2$ for a positive integer $k$, such as $1,3,6,10,\ldots$.

![Example of a rectangle flip](0459_flipping_game_0.png)

The player who leaves the whole board black wins. Denote by $W(N)$ the number of opening moves from which the first player can force a win against any reply. We have $W(1)=1$, $W(2)=0$, $W(5)=8$ and $W(100)=31395$. The eight winning openings for $N=5$ are illustrated below.

![The eight winning openings](0459_flipping_game_1.png)

Compute $W(10^6)$.

[Project Euler #459](https://projecteuler.net/problem=459)
