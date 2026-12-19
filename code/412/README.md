## Gnomon Numbering

For $0\le n<m$, remove the top-right $n\times n$ corner from an $m\times m$ grid to obtain $L(m,n)$. Here is $L(5,3)$.

![The remaining cells](0412_table53.png)

Fill the cells with consecutive integers starting at 1, each used once. A cell's entry must be smaller than the entries immediately below it and to its left whenever they exist. Two examples follow.

![Two valid fillings](0412_tablenums.png)

Let $LC(m,n)$ count these fillings. Given $LC(3,0)=42$, $LC(5,3)=250250$, $LC(6,3)=406029023400$ and $LC(10,5)\bmod76543217=61251715$, find $LC(10000,5000)$ modulo $76543217$.

[Project Euler #412](https://projecteuler.net/problem=412)
