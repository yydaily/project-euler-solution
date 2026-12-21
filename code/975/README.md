## A Winding Path

For coprime odd positive integers $a,b$ define $H_{a,b}(x)=\frac12-\frac{b\cos(a\pi x)+a\cos(b\pi x)}{2(a+b)}$. In the unit cube follow the path $z=H_{a,b}(x)=H_{c,d}(y)$ from $(0,0,0)$ to $(1,1,1)$. The path is unique if $\gcd(a+b,c+d)$ is 2 or 4.

![Paths viewed from above, with height indicated by colour](0975_examples.png)

Let $F(a,b,c,d)$ be its total absolute change in height, ignoring disconnected paths. Examples are $F(3,5,3,7)\approx7.01772$ and $F(7,17,9,19)\approx26.79578$. Let $G(m,n)$ sum $F(p,q,p,2q-p)$ over primes $m\le p<q\le n$. Given $G(3,20)\approx463.80866$, find $G(500,1000)$ to five decimal places.

[Project Euler #975](https://projecteuler.net/problem=975)
