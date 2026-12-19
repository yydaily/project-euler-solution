## Tom and Jerry

Tom and Jerry play on a simple graph with mouseholes as vertices and tunnels as edges. Jerry starts hidden in any hole. Tom inspects one hole each morning, winning on finding Jerry. Every evening Jerry must move to a neighbour if possible. Tom knows the graph but not Jerry's position. Call the graph a Tom graph if he can guarantee capture in finite time.

![The four graphs on three vertices](0690_graphs.jpg)

In the first two examples Tom needs at most three days. Checking the middle vertex twice suffices in the third. The fourth permits indefinite evasion. Let $T(n)$ count Tom graphs on $n$ vertices up to graph isomorphism. Given $T(3)=3$, $T(7)=37$, $T(10)=328$ and $T(20)=1416269$, find $T(2019)$ modulo $1\,000\,000\,007$.

[Project Euler #690](https://projecteuler.net/problem=690)
