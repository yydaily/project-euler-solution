## Comfortable Distance II

A row contains $N$ seats. The first person may choose any seat. Each new arrival chooses a vacant seat as far as possible from the nearest seated person, breaking ties to the left. Nobody may sit next to someone else. The process stops when no seat qualifies.

![Possible choices and resulting occupied seats for N equal to 15](0472_n15.png)

Let $f(N)$ count the starting seats that maximize the final number of occupants. For $N=15$ the maximum is seven people, achieved by nine starting choices. Other examples are $f(1)=1$, $f(20)=6$ and $f(500)=16$.

The sums of $f(N)$ from one through $20$ and through $500$ are $83$ and $13343$. Give the last eight digits of the sum through $10^{12}$.

[Project Euler #472](https://projecteuler.net/problem=472)
