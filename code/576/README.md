## Irrational Jumps

A point jumps counterclockwise by a constant length $l<1$ around a circle of circumference $1$. A gap of length $g$ starts a counterclockwise distance $d$ from the initial point, with $d>0$ and $g+d<1$. Write $S(l,g,d)$ for the total distance jumped through the first landing in the gap. For irrational $l$ this is always finite.

For $l=\sqrt{1/2}$ and $g=0.06$, the values at $d=0.7,0.3543,0.2427$ are respectively $0.7071\ldots$, $1.4142\ldots$ and $16.2634\ldots$.

Define $M(n,g)$ as the maximum over a common valid $d$ of $\sum_{p\le n,\ p\text{ prime}} S(\sqrt{1/p},g,d)$. For instance, $M(3,0.06)=29.5425\ldots$ at $d=0.2427$, and $M(10,0.01)=266.9010\ldots$. Find $M(100,0.00002)$ rounded to four decimal places.

[Project Euler #576](https://projecteuler.net/problem=576)
