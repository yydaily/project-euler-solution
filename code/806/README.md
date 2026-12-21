## Nim on Towers of Hanoi

Index the states along the shortest three-peg Hanoi solution for $n$ disks from 0 through $2^n-1$. Start a Nim game at each state, removing any positive number of disks from a single peg per move. Taking the last disk wins. Let $f(n)$ sum the indices where the first player loses with best play. For $n=4$ those indices are 3, 6, 9 and 12, so $f(4)=30$. Given $f(10)=67518$, compute $f(10^5)$ modulo $10^9+7$.

[Project Euler #806](https://projecteuler.net/problem=806)
