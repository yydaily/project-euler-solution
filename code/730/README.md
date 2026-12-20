## Shifted Pythagorean Triples

For an integer $k\ge0$, a triple of positive integers is $k$-shifted Pythagorean when $p^2+q^2+k=r^2$. It is primitive if $\gcd(p,q,r)=1$.

Let $P_k(n)$ count primitive triples with $p\le q\le r$ and $p+q+r\le n$. For example, $P_0(10000)=703$ and $P_{20}(10000)=1979$. Define $S(m,n)=\sum_{k=0}^m P_k(n)$. Given $S(10,10000)=10956$, find $S(100,10^8)$.

[Project Euler #730](https://projecteuler.net/problem=730)
