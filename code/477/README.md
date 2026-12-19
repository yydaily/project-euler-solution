## Number Sequence Game

Two players take turns removing a number from either end of a line. Each maximizes the sum of the numbers they remove. For example, with $1,2,10,3$ one optimal play takes $1,3,10,2$ in this order, giving the first player $11$.

Let $F(N)$ be the first player's score under optimal play for $N$ terms given by $s_1=0$ and $s_{i+1}=(s_i^2+45)\bmod1000000007$. The sequence starts with $0,45,2070,4284945,753524550,478107844,894218625,\ldots$.

We have $F(2)=45$, $F(4)=4284990$, $F(100)=26365463243$ and $F(10000)=2495838522951$. Find $F(10^8)$.

[Project Euler #477](https://projecteuler.net/problem=477)
