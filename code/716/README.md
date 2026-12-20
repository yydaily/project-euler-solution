## Grid Graphs

On an $H\times W$ grid of vertices, orient each row left or right and each column up or down. Adjacent vertices on each line are joined in its assigned direction. Two vertices are strongly connected when each can reach the other, including a vertex reaching itself. A strongly connected component is a maximal nonempty set of mutually reachable vertices.

There are $2^{H+W}$ assignments. For each graph $\mathcal G$, let $S(\mathcal G)$ count its strongly connected components. The colours below distinguish the four components of a $3\times4$ example.

![Four strongly connected components](0716_gridgraphics.jpg)

Sum $S(\mathcal G)$ over all assignments to obtain $C(H,W)$. Given $C(3,3)=408$, $C(3,6)=4696$, and $C(10,20)\equiv988971143$ modulo $1\,000\,000\,007$, compute $C(10000,20000)$ modulo the same prime.

[Project Euler #716](https://projecteuler.net/problem=716)
