## Stacking Cups

There are $n$ cups $C_1,\ldots,C_n$ of increasing size. Build one tower using each cup once.

![Four cups](0907_four_cups.png)

Consecutive sizes can nest, with the smaller cup inside the larger.

![Nesting](0907_nesting.png)

Sizes differing by two can meet base to base or rim to rim, with opposite orientations.

![Base to base](0907_base_to_base.png)

![Rim to rim](0907_rim_to_rim.png)

Two cups may not both rest rim to rim on one cup.

![Excluded branching arrangement](0907_rim_to_rim_counter_example.png)

Let $S(n)$ count the towers. Given $S(4)=12$, $S(8)=58$ and $S(20)=5560$, find $S(10^7)$ modulo $1000000007$.

[Project Euler #907](https://projecteuler.net/problem=907)
