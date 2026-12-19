## Long Substring with Many Repetitions

Let $L(k,s)$ be the longest length of a substring occurring at least $k$ times in $s$, or zero if none exists. Overlaps are allowed. In bbabcabcabcacba the answers for three and two repetitions are $4$ and $7$, from abca and abcabca.

Let $a_0=0$, $a_{2n}=a_n$, $a_{2n+1}=1-a_n$, $b_n=\lfloor(n+1)/\varphi\rfloor-\lfloor n/\varphi\rfloor$ with $\varphi$ the golden ratio, and $c_n=a_n+b_n-2a_nb_n$. Write $S_n=c_0\cdots c_{n-1}$. The values for $(n,k)=(10,2),(10,3),(100,2),(100,4),(1000,2),(1000,3),(1000,5)$ are respectively $5,2,14,6,86,45,31$. The sum over all $k\ge1$ for $S_{1000}$ is $2460$. Find that sum for $S_{5000000}$.

[Project Euler #691](https://projecteuler.net/problem=691)
