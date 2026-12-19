## A Long Chess Match

Chess players A and B play at least once. After each game they record who leads. The loser prefers to continue and the winner would prefer to stop, so they toss a coin and stop on heads with probability $p$, continuing otherwise. A wins each game with probability $p_A$, B with $p_B$ and the rest are draws.

Let $\mathbb E_A(p_A,p_B,p)$ be the expected number of times A is in the lead after a game. For $(0.25,0.25,0.5)$ and $(0.47,0.48,0.001)$ the expectations are about $0.585786$ and $377.471736$. Define $H(n)=\sum_{k=3}^n\mathbb E_A(1/\sqrt{k+3},1/\sqrt{k+3}+1/k^2,1/k^3)$. Given $H(3)\approx6.8345$, find $H(50)$ to four decimal places.

[Project Euler #661](https://projecteuler.net/problem=661)
