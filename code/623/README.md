## Lambda Count

Lambda calculus uses variables from an unlimited alphabet, applications $(M\,N)$ and abstractions $(\lambda x.M)$. A variable costs one symbol. Parentheses, the dot, the parameter and $\lambda$ each count as one symbol too. Spaces are free.

The nearest enclosing abstraction with the same parameter binds a variable occurrence. A term is closed when all occurrences are bound. For example $(\lambda x.x)$ is closed but $(\lambda x.(x\,y))$ has a free $y$. Renaming bound variables without changing their bindings gives equivalent terms. Thus $(\lambda x.(\lambda y.(x\,y)))$ and $(\lambda y.(\lambda x.(y\,x)))$ agree, whereas $(\lambda x.(\lambda x.(x\,x)))$ binds both uses to the inner parameter.

Let $\Lambda(n)$ count closed terms of at most $n$ symbols up to this equivalence. We have $\Lambda(6)=1$, $\Lambda(9)=2$, $\Lambda(15)=20$ and $\Lambda(35)=3166438$. Find $\Lambda(2000)$ modulo $1000000007$.

[Project Euler #623](https://projecteuler.net/problem=623)
