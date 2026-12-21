## Random Dealings

Begin with $n$ cards in separate piles. Each round, pick up one uniformly random pile and transfer its top card to another uniformly random pile. Return the other cards from the picked pile as separate singletons. Score the bitwise XOR of all pile sizes after each round, including the round ending with one pile. Let $X(n)$ be the expected total. Given $X(2)=2,X(4)=14,X(10)=1418$, find $X(10^4)$ modulo $10^9+7$.

[Project Euler #973](https://projecteuler.net/problem=973)
