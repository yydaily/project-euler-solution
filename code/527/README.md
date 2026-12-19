## Randomized Binary Search

An integer $t$ is uniform on $[1,n]$. Guess an integer $g$ and learn whether it is below, equal to or above $t$. Begin with $L=1,H=n$ and, after an unsuccessful guess, replace $L$ by $g+1$ or $H$ by $g-1$ as appropriate. A final confirming guess is required even if only one option remains. Standard binary search guesses $\lfloor(L+H)/2\rfloor$. Bob instead guesses uniformly from the inclusive interval $[L,H]$.

Let $B(n)$ and $R(n)$ be the respective expected numbers of guesses. Given $B(6)=2.33333333$ and $R(6)=2.71666667$ to eight decimal places, find $R(10^{10})-B(10^{10})$ to eight decimal places.

[Project Euler #527](https://projecteuler.net/problem=527)
