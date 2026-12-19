## Squarefree Gaussian Integers

A Gaussian integer is $a+bi$ with integer $a,b$ and $i^2=-1$. The ordinary integers have $b=0$. Its norm is $a^2+b^2$. Units are the norm-one elements $1,i,-1,-i$. Call an element proper when $a>0,b\ge0$. A nonzero Gaussian integer divides another when the quotient is Gaussian, so both coordinates of $(a+bi)/(c+di)=((ac+bd)+(bc-ad)i)/(c^2+d^2)$ must be integers. For instance $2/(1+i)=1-i$.

A Gaussian prime has no divisors except units and its own unit multiples. Thus $1+2i$ is prime but $2$ is not. Every nonzero Gaussian integer factors uniquely up to order as a unit times proper Gaussian primes. An element is squarefree if no such prime is repeated. Units and primes are squarefree. For example $2=-i(1+i)^2$ is not squarefree, whereas $1+3i=(1+i)(2+i)$ is.

Let $f(n)$ count proper squarefree Gaussian integers of norm at most $n$. For $n=10$ the seven are $1,1+i,1+2i,1+3i,2+i,3,3+i$. The others $2,2+2i$ have repeated factors. Given $f(100)=54$, $f(10000)=5218$ and $f(10^8)=52126906$, find $f(10^{14})$.

[Project Euler #556](https://projecteuler.net/problem=556)
