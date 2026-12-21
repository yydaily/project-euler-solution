## Bounded Binary Search

Find a hidden $x$ in $1,\ldots,N$ by asking whether it exceeds chosen thresholds. Ordinary binary search needs zero, one and six questions for $N=1,2,64$ respectively, but even a small $x$ may need all six.

Let $Q(N,d)$ minimize the worst-case question count while requiring at most $x+d$ questions for each $x$. Given $Q(N,0)=N-1$, $Q(7,1)=3$ and $Q(777,2)=10$, find $\sum_{d=0}^7\sum_{N=1}^{7^{10}}Q(N,d)$.

[Project Euler #887](https://projecteuler.net/problem=887)
