## Falling Bottles

A triangular stack of wine bottles has $n$ layers, with one bottle on top and $n$ at the bottom. The picture shows four layers.

![Stack of four layers](0726_FallingBottles.jpg)

Take any bottle. If no bottle touches the space from above, the collapse stops. Otherwise choose one touching it from above to fall into the space, and repeat at the new vacancy. For example, taking A permits three paths via B or via C and then D or E.

Let $f(n)$ count ways of emptying the stack, distinguishing both the selected bottles and all collapse choices. Given $f(1)=1$, $f(2)=6$, $f(3)=1008$, find $S(10000)$ modulo $1\,000\,000\,033$ for $S(n)=\sum_{k=1}^n f(k)$.

[Project Euler #726](https://projecteuler.net/problem=726)
