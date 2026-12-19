## Constrained Permutations

Write a permutation as a list $(p_1,\ldots,p_k)$ indicating $p_i\mapsto i$, allowing the empty permutation. An occurrence of a pattern is a subsequence with the same pairwise order as the pattern. In $(314625)$ the pattern $1243$ occurs at positions $(1,3,4,6)$ and $(2,3,4,6)$.

Let $f(n,m)$ count permutations of length at most $n$ avoiding $1243$ and containing at most $m$ occurrences of $21$. For example $f(2,0)=3$ counts the empty list, $(1)$ and $(1,2)$. Given $f(4,5)=32$ and $f(10,25)=294400$, find $f(10^{18},40)$ modulo $1000000007$.

[Project Euler #631](https://projecteuler.net/problem=631)
