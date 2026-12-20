## Range of Periodic Sequence

Start with a real number $a_0$ and iterate $a_{n+1}=a_n-1/a_n$. Some starting values give periodic sequences. For instance, $1/\sqrt2$ and $-1/\sqrt2$ alternate, giving range $\sqrt2$, the difference between the largest and smallest terms.

Let $S(P)$ sum the ranges for all starting values whose least period is at most $P$. Cyclic shifts count separately, so $S(2)=2\sqrt2$. Given $S(3)\approx14.6461$ and $S(5)\approx124.1056$, find $S(25)$ rounded to four decimal places.

[Project Euler #729](https://projecteuler.net/problem=729)
