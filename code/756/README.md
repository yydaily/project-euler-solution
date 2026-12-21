## Approximating a Sum

Let $S=\sum_{k=1}^n f(k)$. Choose a uniformly random subset of $m$ distinct indices in increasing order $0=X_0<X_1<\cdots<X_m\le n$. Approximate $S$ by $S^*=\sum_{i=1}^m f(X_i)(X_i-X_{i-1})$. The expected error $E[S-S^*]$ is $2525/1326\approx1.904223$ for $f(k)=k,n=100,m=50$ and approximately $5842.849907$ for Euler's totient $f(k)=\varphi(k),n=10^4,m=100$. Compute the expected error for $\varphi$, $n=12345678$, $m=12345$, rounded to six decimal places.

[Project Euler #756](https://projecteuler.net/problem=756)
