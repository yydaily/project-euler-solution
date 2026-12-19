## Frictionless Tube

A horizontal frictionless tube of length $L$ mm and diameter $20$ mm is sealed in the west and open in the east. It contains $N$ marbles of diameter $20$ mm, moving east or west at speed $v$. Colliding marbles reverse their directions elastically. A marble also reverses at the west wall. At the east end it exits and no longer interacts.

Let $r_1=6563116$, $r_{j+1}=r_j^2\bmod32745673$. From west to east, the gap before marble $j$ is $1+(r_j\bmod1000)$ mm, measured from the west wall for the first one and between adjacent surfaces thereafter. Marble $j$ moves east for $r_j\le10000000$, otherwise west.

The first three gaps are $117,432,173$ mm, giving centre positions $127,579,772$ mm and directions east, west, west. Let $d(L,N,j)$ be the distance travelled by marble $j$ until its centre reaches the east end. Given $d(5000,3,2)=5519$, $d(10000,11,6)=11780$ and $d(100000,101,51)=114101$, find $d(1000000000,1000001,500001)$.

[Project Euler #653](https://projecteuler.net/problem=653)
