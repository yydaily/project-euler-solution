## Prime Mountain Range

Mountain $k$ rises by $p_{2k-1}$ and descends by $p_{2k}$, where $p_i$ is the $i$th prime. Each slope makes an angle of $45^\circ$ with the horizontal.

![Sight line from peak three](0569-prime-mountain-range.gif)

Tenzing visits the summits in order from the lowest. From summit $k$ he counts the earlier summits he can see, denoting the count by $P(k)$. The red sight line shows that only summit two is visible from summit three. From summit nine he can see summits five, seven and eight. Thus $P(3)=1$ and $P(9)=3$.

Given $\sum_{k=1}^{100}P(k)=227$, find $\sum_{k=1}^{2500000}P(k)$.

[Project Euler #569](https://projecteuler.net/problem=569)
