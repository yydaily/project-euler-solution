## Kaprekar Constant

Pad a number with leading zeros to a fixed length. Subtract the ascending arrangement of its digits from the descending one and repeat. For four decimal digits $7641-1467=6174$, and $0837$ gives $8730-0378=8352$ followed by $8532-2358=6174$. Equal digits give zero. A unique nonzero fixed point need not exist in other bases or lengths, since cycles or multiple limits are possible.

For five digits in base $b=6t+3\ne9$ in the range below, the Kaprekar constant $C_b$ exists. Examples are $(10,4,14,9,5)_{15}$ and $(14,6,20,13,7)_{21}$. Set $s_b(i)=0$ for $C_b$ and for five identical digits. Otherwise let it count the iterations needed to reach $C_b$.

Write $S(b)=\sum_{0<i<b^5}s_b(i)$. Given $S(15)=5274369$ and $S(111)=400668930299$, find the last 18 digits of $\sum_{k=2}^{300}S(6k+3)$.

[Project Euler #414](https://projecteuler.net/problem=414)
