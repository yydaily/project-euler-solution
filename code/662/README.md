## Fibonacci Paths

Alice travels on a lattice. She may move from $(a,b)$ to $(a+x,b+y)$ when $x,y$ are nonnegative integers and $\sqrt{x^2+y^2}$ is a Fibonacci number in $1,2,3,5,8,13,\ldots$. The red points below are possible destinations from the blue point.

![Fibonacci moves](0662_fibonacciwalks.png)

Let $F(W,H)$ count paths from $(0,0)$ to $(W,H)$. Given $F(3,4)=278$ and $F(10,10)=215846462$, compute $F(10000,10000)$ modulo $1000000007$.

[Project Euler #662](https://projecteuler.net/problem=662)
