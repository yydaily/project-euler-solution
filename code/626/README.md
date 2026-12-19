## Counting Binary Matrices

Two binary matrices are equivalent if one can be transformed into the other by swapping two rows, swapping two columns, complementing a row or complementing a column, any number of times. For example, start with rows $101,001,000$. Complement column three and swap the first two rows to get $000,100,001$.

Let $c(n)$ be the maximum size of a collection of pairwise inequivalent $n\times n$ binary matrices. Given $c(3)=3$, $c(5)=39$, $c(8)=656108$, find $c(20)$ modulo $1001001011$.

[Project Euler #626](https://projecteuler.net/problem=626)
