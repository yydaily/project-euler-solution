## Mirror Power Sequence

For integers $n,e>1$ a mirror power sequence is an infinite integer sequence satisfying $a_i>1$ and $a_{i+1}=\min(a_i^e,n-a_i^e)$ for every $i\ge0$. For $(18,2)$ there are two, alternating $2$ and $4$ with either starting point. The triple $(n,e,a_0)$ determines the sequence, but most triples fail, and none work for $n<6$.

Let $C(n)$ count such sequences over all $e$, and put $D(N)=\sum_{n=2}^N C(n)$. The values for $N=10,100,1000,10^6,10^{12}$ are $2,21,69,1303,1014800$. Find $D(10^{18})$.

[Project Euler #617](https://projecteuler.net/problem=617)
