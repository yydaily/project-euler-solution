## Steps in Euclid's Algorithm

Start with positive integers $(x_0,y_0)$ and iterate $(x_i,y_i)=(y_{i-1},x_{i-1}\bmod y_{i-1})$. The first index $i$ with $y_i=0$ is the Euclidean algorithm step count $E(x_0,y_0)$.

For example $E(1,1)=1$, $E(10,6)=3$ and $E(6,10)=4$. Let $S(N)=\sum_{x=1}^N\sum_{y=1}^N E(x,y)$. Given $S(1)=1$, $S(10)=221$ and $S(100)=39826$, compute $S(5000000)$.

[Project Euler #433](https://projecteuler.net/problem=433)
