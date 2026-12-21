## Paper Cutting

Start with one rectangle of integer side lengths. Players alternate choosing a piece and making both a horizontal and a vertical cut to form four smaller rectangles with positive integer sides. A player unable to move loses.

Let $C(w,h)$ be the number of winning first moves on a $w\times h$ sheet. The figure shows all four wins for $C(5,3)=4$.

![Winning cuts for a five by three sheet](0933_PaperCutting3.jpg)

Define $D(W,H)=\sum_{w=2}^W\sum_{h=2}^H C(w,h)$. Given $D(12,123)=327398$, find $D(123,1234567)$.

[Project Euler #933](https://projecteuler.net/problem=933)
