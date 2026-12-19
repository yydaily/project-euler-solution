## Patterned Cylinders

Cover an infinite cylinder with congruent coloured rectangular stickers, edge aligned with the axis and four meeting at each corner. The pattern repeats after $a>0$ stickers along the axis, possibly with a shorter period dividing $a$. The circumference holds $b$ stickers.

Let $f(m,a,b)$ count patterns using exactly $m$ distinct colours, identifying patterns related by translations along the axis, reflections, rotations or their combinations. Given $f(2,2,3)=11$, $f(3,2,3)=56$, $f(2,3,4)=156$ and, modulo $1000000007$, $f(8,13,21)=49718354$, $f(13,144,233)=907081451$, compute $\sum_{i=4}^{40}f(i,F_{i-1},F_i)$ modulo the same prime, where $F_0=0,F_1=1$ and $F_i=F_{i-1}+F_{i-2}$.

[Project Euler #651](https://projecteuler.net/problem=651)
