## Binary Blackboard

Oscar and Eric start with the binary digits of a positive integer $n$ on a board. Starting with Oscar, they take turns appending a positive integer in binary while keeping the total at most $2n$. Once no move remains, Oscar wins if the board has an odd number of ones. Otherwise Eric wins.

Sum the starting values $n\le 2^N$ for which Eric can force a win, calling this $S(N)$. The first such values are $1,3,4,7,15,16$, giving $S(4)=46$. Also $S(12)=54532$ and $S(1234)\equiv690421393$ modulo $1\,000\,000\,007$. Compute $S(12\,345\,678)$ modulo the same prime.

[Project Euler #711](https://projecteuler.net/problem=711)
