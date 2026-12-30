from math import gcd
import numpy as np
from numba import njit


@njit
def solve(n):
    root = int(n**0.5)
    limit = max(2, n//3)
    # Count primitive ratios a:b with a>b and ab nonsquare by a+b.
    counts = np.arange(limit+1, dtype=np.int64)
    for p in range(2, limit+1):
        if counts[p] == p:
            for i in range(p, limit+1, p):
                counts[i] -= counts[i]//p
    for i in range(1, limit+1):
        counts[i] //= 2
    # One radical: all distinct pairs, minus multiples of coprime squares.
    single = (n-1)**2//4
    for a in range(2, root+1):
        for b in range(1, a):
            if a*a+b*b > n:
                break
            if gcd(a, b) == 1:
                single -= n//(a*a+b*b)
                if a*a+b*b <= limit:
                    counts[a*a+b*b] -= 1

    # Prefix sums let us combine all t with the same floor(n/(s*t)).
    for i in range(1, limit+1):
        counts[i] += counts[i-1]
    double = 0
    for s in range(3, root+1):
        c = counts[s]-counts[s-1]
        bound = n//s
        double += c*c*(bound//s)
        t = s+1
        while t <= bound:
            q = bound//t
            end = bound//q
            double += 2*c*(counts[end]-counts[t-1])*q
            t = end+1

    # Group the smaller member of each pair by the squarefree part of ab.
    kernel = np.arange(root+1, dtype=np.int32)
    for d in range(1, root+1):
        m = 2
        while d*m*m <= root:
            kernel[d*m*m] = kernel[d]
            m += 1

    size = n//4+1
    head = np.zeros(size, np.int32)
    link = np.empty(size, np.int32)
    value = np.empty(size, np.int32)
    index = 0
    for s in range(root, 2, -1):
        for a in range(1, (s+1)//2):
            b = s-a
            if gcd(a, b) != 1:
                continue
            r = kernel[a]*kernel[b]
            if r != 1:
                index += 1
                value[index] = s
                link[index] = head[r]
                head[r] = index

    # Remove pairs with the same squarefree part.
    for d in range(1, root//2+1):
        for e in range(d+1, (size-1)//d+1):
            first = head[d*e]
            if not first:
                continue
            bound = n//value[first]
            v = 1
            while e*v*v+d <= bound:
                b = e*v*v
                if gcd(d, v) != 1:
                    v += 1
                    continue
                u = 1
                while d*u*u+b <= bound:
                    a = d*u*u
                    if gcd(u, e*v) == 1:
                        t = a+b
                        cap = n//t
                        j = first
                        while j and value[j] <= t and value[j] <= cap:
                            s = value[j]
                            double -= (1 if s == t else 2)*(cap//s)
                            j = link[j]
                    u += 1
                v += 1
    return single + double//2


if __name__ == "__main__":
    print(solve(5_000_000))
