## Product of Head Counts

Alice and $n$ friends sit around a table, taking turns with one biased coin, Alice first. Each person counts their own heads. The game stops when Alice first tosses heads. She multiplies all her friends' head counts to obtain a random number.

For example, with Bob, Charlie and Dawn following Alice, the tosses THHH, TTTT, THHT, H give counts $2,2,1$ and product $4$.

Let $e(n,p)$ be the expected product when the probability of tails is $p$. For any fixed $n$ this is a polynomial, for instance $e(3,p)=p^3+4p^2+p$. Write $c(n,k)$ for the coefficient of $p^k$, so $c(3,1)=1$, $c(3,2)=4$ and $c(3,3)=1$.

Given $c(100,40)\equiv986699437\pmod{10^9+7}$, find $c(10000000,4000000)\bmod(10^9+7)$.

[Project Euler #602](https://projecteuler.net/problem=602)
