## Rolling Square

A square of side $0<b<1$ rolls clockwise without slipping inside a unit square. The squares start with a common corner. One step pivots about a touching vertex until another vertex touches the outer square. The first three steps for $b=5/13$ are shown below.

![Three clockwise pivots](0935_rolling.png)

Count the values of $b$ that return to the initial position in at most $N$ steps, ignoring the orientation of the small square. The first returns for $1/2$ and $5/13$ take 4 and 24 steps respectively.

For $N=6$ the four lengths are $1/2$, $2-\sqrt2$, $2+\sqrt2-\sqrt{2+4\sqrt2}$ and $8-5\sqrt2+4\sqrt3-3\sqrt6$. The first three return in four steps and the last in six. Given also $F(100)=805$, find $F(10^8)$.

[Project Euler #935](https://projecteuler.net/problem=935)
