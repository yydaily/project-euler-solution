## Finite Sequence Generator

Choose integers $x>y>0$. Start at $a_x=y$ and set $a_{z+1}=a_z^2\bmod z$ for successive $z\ge x$. Stop upon reaching zero or one, counting the last term in the length $l(x,y)$. For $(x,y)=(5,3)$ the 29 terms are

$3,4,4,2,4,7,9,4,4,3,9,6,4,16,4,16,16,4,16,3,9,6,10,19,25,16,16,8,0$.

Let $g(x)=\max_{1\le y<x}l(x,y)$ and $f(n)=\max_{2\le x\le n}g(x)$. Given $g(5)=29$, $f(100)=145$ and $f(10000)=8824$, compute $f(3000000)$.

[Project Euler #693](https://projecteuler.net/problem=693)
