## Stone Game Solitaire

Begin with $n$ labelled piles of $n-1$ stones each and zero points. On each turn remove a total of $n$ stones from two piles. Taking $a,b$ stones scores $\min(a,b)$. If play gets stuck before all piles empty, the final score is zero. For $n=4$, taking $(3,1)$ three times can score 3, a sequence with a middle $(2,2)$ can score 4, and a stuck sequence scores 0. Let $F(n)$ sum final scores over all successful sequences. Given $F(3)=12$, $F(4)=360$ and $F(8)=16785941760$, find $F(100)$ modulo $10^9+7$.

[Project Euler #960](https://projecteuler.net/problem=960)
