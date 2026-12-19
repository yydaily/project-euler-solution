## Drunken Tower of Hanoi

A room has squares $1,\ldots,k$ in a row and three rods at $a,b,c$. There are $n$ disks stacked on the rod at $a$, largest at the bottom. Bob starts at $b$ and must move the stack to $c$. Only the top disk may be picked up, one at a time, and no larger disk can rest on a smaller one. Bob must be at a rod to pick up or put down a disk.

Each step takes him one square left or right with equal probability, except at an endpoint where he must walk inward. He controls when to pick up and put down disks and minimizes the number of pickups. The illustration uses $(n,k,a,b,c)=(3,7,2,4,6)$.

![Three-disk example](0497_hanoi.gif)

Write $E(n,k,a,b,c)$ for the expected distance travelled under this strategy. It is always integral. Two examples are $E(2,5,1,3,5)=60$ and $E(3,20,4,9,17)=2358$. Find the last nine digits of $\sum_{n=1}^{10000} E(n,10^n,3^n,6^n,9^n)$.

[Project Euler #497](https://projecteuler.net/problem=497)
