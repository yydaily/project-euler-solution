## Unpredictable Permutations

List the permutations of $\{1,\ldots,N\}$ lexicographically, numbering them from one. A permutation $P$ is unpredictable if no indices $i<j<k$ satisfy $P(i)+P(k)=2P(j)$. For example, $(3,4,2,1)$ fails because of the subsequence $(3,2,1)$.

Let $S(N)$ be the first position occupied by an unpredictable permutation. For $N=4$ the list starts with $(1,2,3,4)$, $(1,2,4,3)$ and $(1,3,2,4)$, so $S(4)=3$. Also $S(8)=2295$ and $S(32)\equiv641839205$ modulo $1\,000\,000\,007$. Find $S(2^{25})$ modulo this prime.

[Project Euler #720](https://projecteuler.net/problem=720)
