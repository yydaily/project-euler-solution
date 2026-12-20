## Total Inversion Count of Divided Sequences

The inversion count of a digit sequence is the minimum number of adjacent swaps needed to put the digits in nondecreasing order. For example, five swaps suffice and are necessary for $34214$, as in $34214\to32414\to23414\to23144\to21344\to12344$.

Replace each digit independently with any positive divisor of that digit. For $332$ the eight possible sequences are $332,331,312,311,132,131,112,111$.

Concatenate all primes below $N$ in increasing order, omitting every zero digit, to form $G(N)$. For instance $G(20)=235711131719$. Let $F(N)$ sum the inversion counts over all divided sequences of $G(N)$. Given $F(20)=3312$ and $F(50)=338079744$, compute $F(10^8)$ modulo $1\,000\,000\,007$.

[Project Euler #705](https://projecteuler.net/problem=705)
