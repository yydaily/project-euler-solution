## Different Dice

Emulate a fair $n$-sided die using fair five- and six-sided dice. The order of dice must be fixed in advance, although the process may stop early. Each die rolled costs one roll.

For 28 outcomes one can generate 30 possibilities and accept 28, turn the two leftovers into 60 possibilities and accept 56, then repeatedly expand the four leftovers into 144 and accept 140. This achieves the optimal $R(28)\approx2.142476$ expected rolls. For eight outcomes repeatedly using the five-sided die gives $R(8)\approx2.083333$.

Let $S(n)=\sum_{k=2}^n R(k)$. Given $S(30)\approx56.054622$, find $S(1000)$ to six decimal places.

[Project Euler #863](https://projecteuler.net/problem=863)
