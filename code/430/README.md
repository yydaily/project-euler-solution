## Range Flips

Place $N$ two-sided disks in a row, indexed from $1$ to $N$. Each has a black face and a white face, initially white side up. In each turn choose $A$ and $B$ independently and uniformly from the indices, allowing equality. Turn over every disk from the smaller index to the larger one, including both ends.

The illustration uses $N=8$ with $(A,B)=(5,2)$ on turn one and $(4,6)$ on turn two.

![Two interval flips](0430_flips.gif)

Let $E(N,M)$ be the expected count of white faces after $M$ turns. Examples are $E(3,1)=10/9$, $E(3,2)=5/3$, $E(10,4)\approx5.157$ and $E(100,10)\approx51.893$.

Evaluate $E(10^{10},4000)$ rounded to two decimal places.

[Project Euler #430](https://projecteuler.net/problem=430)
