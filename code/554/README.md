## Centaurs on a Chess Board

A centaur can make any move of either a chess king or a knight. Here are the moves on an eight by eight board.

![Centaur moves](0554-centaurs.png)

At most $n^2$ non-attacking centaurs fit on a $2n$ by $2n$ board. Let $C(n)$ count placements attaining this maximum. Given $C(1)=4$, $C(2)=25$, $C(10)=1477721$ and Fibonacci numbers $F_1=F_2=1$, $F_i=F_{i-1}+F_{i-2}$ for $i>2$, find $\sum_{i=2}^{90}C(F_i)$ modulo $10^8+7$.

[Project Euler #554](https://projecteuler.net/problem=554)
