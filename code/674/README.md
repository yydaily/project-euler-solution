## Solving $\mathcal{I}$-equations

Define $\mathcal I(x,y)=(1+x+y)^2+y-x$. An expression is a variable named by one or more letters, or an application of $\mathcal I$ to two expressions. Examples are $x$, $\mathcal I(x,y)$ and $\mathcal I(\mathcal I(x,ab),x)$. The least simultaneous value of two expressions is the smallest value they can share for one assignment of nonnegative integers, or zero if they cannot agree.

Take $A=\mathcal I(x,\mathcal I(z,t))$, $B=\mathcal I(\mathcal I(y,z),y)$ and $C=\mathcal I(\mathcal I(x,z),y)$. For $A,B$ the minimum is $23$ at $x=3,y=1,z=t=0$. For $A,C$ equality is impossible. The three pair values total $26$.

Sum these minima over all unordered pairs of distinct expressions in [the input file](0674_i_expressions.txt). Report the last nine digits.

[Project Euler #674](https://projecteuler.net/problem=674)
