## Optimal Card Stacking

Cards labelled $1$ through $N$ start in a row. A stack may be dragged horizontally onto another when the combined stack is in sequence. The cost is the horizontal distance moved. Combine all the cards into one stack with minimum total cost.

![A minimum-cost sequence of drags](0750_optimal_card_stacking.png)

Card position $n$ initially contains label $3^n\bmod(N+1)$ for $1\le n\le N$. Let $G(N)$ be the minimum cost when this gives a permutation. For $N=6$ the row is $3,2,6,4,5,1$, and $G(6)=1+3+1+1+2=8$. Given $G(16)=47$, find $G(976)$.

[Project Euler #750](https://projecteuler.net/problem=750)
