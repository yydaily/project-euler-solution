## Stone Game IV

Two players alternate removing stones from a heap of $n$. The first move must take at least one and fewer than $n$. After a move of size $m$, the next player may take from 1 through $\lfloor rm\rfloor$ stones for a fixed $r>0$, without exceeding the remaining heap. A player unable to move loses.

Let $L(r)$ list initial sizes won by the second player. At $r=0.5$ this is just 1, at $r=1$ the powers of two, and at $r=2$ the sequence $1,2,3,5,8,\ldots$. A transition $q$ separates different sets for every $0<s<q<t$. In increasing order $T(1)=1$, $T(2)=2$ and $T(22)\approx6.3043478261$. Find $T(123456)$ to ten decimal places.

[Project Euler #870](https://projecteuler.net/problem=870)
