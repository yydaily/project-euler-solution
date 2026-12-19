## Reciprocal Games I

Tom's generator resets each of $n$ lamps independently. Each is on with probability $1/2$, regardless of earlier states. Tom and Jerry play two games of $n$ rounds each. In each round a uniformly random integer $k$ from $1$ through $n$ is chosen. Jerry receives $1/k$ on a win and zero otherwise.

In game A Tom activates the generator once. Jerry wins if exactly $k$ lamps light up. In game B Tom repeatedly activates it until exactly $k$ lamps are on. Jerry does the same independently and wins only if the two final patterns coincide. Denote Jerry's expected total payouts by $J_A(n)$ and $J_B(n)$. To eight decimal places, $J_A(6)=0.39505208$ and $J_B(6)=0.43333333$.

Let $S(m)=\sum_{n=1}^m (J_A(n)+J_B(n))$. For example, $S(6)=7.58932292$ to eight decimal places. Find $S(123456789)$ to eight decimal places.

[Project Euler #567](https://projecteuler.net/problem=567)
