## Fibonacci Primitive Roots

The powers of $8$ modulo $11$ for exponents $0$ through $9$ are $1,8,9,6,4,10,3,2,5,7$. They visit every nonzero residue, and each successive pair sums modulo $11$ to the next term, including the wrap from $5+7$ to $1$.

Call a primitive root $g$ modulo a prime $p$ a Fibonacci primitive root when $g^n+g^{n+1}\equiv g^{n+2}\pmod p$ for every $n\ge0$. Among primes below $10000$, exactly $323$ have such a root, with sum $1480491$.

Find the sum of all primes strictly below $100000000$ having at least one Fibonacci primitive root.

[Project Euler #437](https://projecteuler.net/problem=437)
