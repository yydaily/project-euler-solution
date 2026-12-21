## Banana Beaver

A beaver begins at 0 with $N$ bananas on an empty integer line. At $x$ it checks $x,x+1$. If both hold bananas it picks up the right one and moves left one. If only the left holds one it picks that up and moves right two. If only the right holds one it transfers it to the left and moves right two. If both are empty it must deposit one at each of $x-1,x,x+1$ and move left two, or stop if carrying fewer than three. With at least five bananas it reaches $-1$ after five steps with bananas at $-2,-1,0,1,2$. Given that the final position is $1499$ for $N=1000$, find it for $N=10^{18}$.

[Project Euler #993](https://projecteuler.net/problem=993)
