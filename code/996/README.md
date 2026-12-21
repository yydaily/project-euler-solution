## Overtakes

Start with $n$ ranked tennis players. Each day two adjacent players play. A win by the lower player swaps them and counts as one overtake for that player. Otherwise the ranking stays fixed.

Count distinct vectors of individual overtake totals achievable after $k$ days with the initial ranking restored. For example, from $ABC$ the successive rankings $ACB,ACB,CAB,CAB,ACB,ABC$ give totals $(1,1,2)$.

Given $F(3,4)=8$ and $F(12,34)=2457178250$, evaluate $F(123,4567891)$ modulo $1234567891$.

[Project Euler #996](https://projecteuler.net/problem=996)
