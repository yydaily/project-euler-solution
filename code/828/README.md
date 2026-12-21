## Numbers Challenge

Each line of [number-challenges.txt](https://projecteuler.net/resources/documents/0828_number_challenges.txt) lists a target, a colon and six comma-separated numbers. Form the target with any subset of the six entries, using each entry at most once. Only addition, subtraction, multiplication and division are allowed. Every intermediate result must be a positive integer.

The score is the sum of the entries used. For the first line, $211:2,3,4,6,7,25$, the expression $(3+6)\times25-(4\times7)/2$ scores 47, while $(25-2)(6+3)+4$ scores 40, the minimum.

For row $n$ let $s_n$ be the minimum score or zero if impossible. Compute $\sum_{n=1}^{200}3^n s_n$ modulo $1005075251$. Save the input file as `data` in the working directory.

[Project Euler #828](https://projecteuler.net/problem=828)
