## Flexible Digit Sum

One step on a positive integer inserts plus signs at selected boundaries in its base $B$ digit string, then evaluates the sum. Thus decimal $123$ may give $123$, $1+23=24$, $12+3=15$ or $1+2+3=6$. Let $f(n,B)$ be the fewest steps to reach a single digit. For example $f(7,10)=0$ and $f(123,10)=1$.

Let $g(n,B_1,B_2)$ sum the positive integers $i\le n$ with $f(i,B_1)=f(i,B_2)$. Given $g(100,10,3)=3302$, find $g(10^7,10,3)$.

[Project Euler #637](https://projecteuler.net/problem=637)
