## Torpids

In Oxford's annual Torpids a division of $n$ boats, typically thirteen, starts simultaneously. They are ranked by past performance and spaced $40$ metres apart. The highest-ranked starts furthest upstream. The finish is $L$ metres upstream of the lowest-ranked boat's start, normally about $1800$ metres.

Each boat rows upstream until finishing or catching a boat ahead. When two boats draw level, the one catching up has bumped the other and retires. The boat caught continues and can be bumped repeatedly. Ignore the boats' lengths and river current. A boat initially below another overtakes it in the new rankings exactly when it bumps that boat directly or through a chain of boats that subsequently bump one another.

Boat $j$ has constant speed $v_j=-\log X_j$ metres per second relative to the bank, where all $X_j$ are independent and uniform on $(0,1)$. Let $p(n,L)$ be the probability that the change in ranking is an even permutation.

For $n=3,L=160$ list boats from lowest to highest as $A,B,C$. The possible outcomes are

| Bumps | New order | Parity | Probability |
| --- | --- | --- | --- |
| None | ABC | Even | $4/15$ |
| B catches C | ACB | Odd | $8/45$ |
| A catches B | BAC | Odd | $1/3$ |
| B catches C, then A catches C | CAB | Even | $4/27$ |
| A catches B, then B catches C | CBA | Odd | $2/27$ |

Thus $p(3,160)=56/135$. Also $p(4,400)=0.5107843137$ rounded to ten decimal places. Find $p(13,1800)$ to ten decimal places.

[Project Euler #597](https://projecteuler.net/problem=597)
