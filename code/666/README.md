## Polymorphic Bacteria

Consider a discrete branching process. In one example each type $\alpha$ individual independently becomes either two of type $\alpha$ or three of type $\beta$ with equal probability. Each $\beta$ independently becomes one $\alpha$ and one $\beta$, or disappears, also equiprobably. Starting from one $\alpha$, extinction and survival probabilities are about $0.07243802$ and $0.92756198$.

More generally $S_{k,m}$ has types $0,\ldots,k-1$. Put $r_0=306$, $r_{t+1}=r_t^2\bmod10007$. At each minute every individual of type $i$ independently chooses a uniform integer $0\le j<m$ and uses $q=r_{im+j}\bmod5$. The offspring for $q=0,1,2,3,4$ respectively are none, two of type $i$, one of type $2i\bmod k$, three of type $(i^2+1)\bmod k$, or one each of types $i$ and $(i+1)\bmod k$.

Let $P_{k,m}$ be the probability of eventual extinction from one type-zero individual. The example is $S_{2,2}$. Given $P_{4,3}\approx0.18554021$ and $P_{10,5}\approx0.53466253$, find $P_{500,10}$ to eight decimal places.

[Project Euler #666](https://projecteuler.net/problem=666)
