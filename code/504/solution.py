from math import gcd, isqrt


def solve(m):
    square = bytearray(4*m*m+1)
    for i in range(1, isqrt(2*m*m)+1):
        square[2*i*i] = 1
    g = [[gcd(a, t) for t in range(m+1)] for a in range(m+1)]

    total = 0
    for a in range(1, m+1):
        for c in range(a, m+1):
            # Twice the interior count is part[b]+part[d]+2.
            part = [(a+c)*t-g[a][t]-g[c][t] for t in range(m+1)]
            # Keep (a,c) <= (b,d) lexicographically, doubling distinct pairs.
            ways = (1 if a == c else 2)*square[part[a]+part[c]+2]
            ways += 4*sum(square[part[a]+v+2] for v in part[c+1:])
            for b in range(a+1, m+1):
                u = part[b]
                ways += 2*square[2*u+2]
                ways += 4*sum(square[u+v+2] for v in part[b+1:])
            total += ways if a == c else 2*ways
    return total


if __name__ == "__main__":
    print(solve(100))
