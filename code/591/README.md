## Best Approximations by Quadratic Integers

For positive nonsquare $d$, real numbers can be approximated arbitrarily closely by $a+b\sqrt d$ with integers $a,b$. For instance the bounds $4375636191520\sqrt2-6188084046055<\pi<721133315582\sqrt2-1019836515172$ approximate $\pi$ to precision $10^{-13}$.

Write $BQA_d(x,n)$ for the closest such value to $x$ with $|a|,|b|\le n$, and define $I_d(a+b\sqrt d)=a$. Examples are $BQA_2(\pi,10)=6-2\sqrt2$, $BQA_5(\pi,100)=26\sqrt5-55$, $BQA_7(\pi,10^6)=560323-211781\sqrt7$ and $I_2(BQA_2(\pi,10^{13}))=-6188084046055$.

Sum $|I_d(BQA_d(\pi,10^{13}))|$ over the positive nonsquares $d<100$.

[Project Euler #591](https://projecteuler.net/problem=591)
