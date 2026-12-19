from math import gcd
from numba import njit

MOD = 10**9


@njit
def content(a, b, c):
    return gcd(gcd(abs(a), abs(b)), abs(c))


@njit
def solve(n):
    total = 0
    bound = int(n**0.5)
    for w in range(bound+1):
        start = -bound + ((w+bound+1) % 2)
        for x in range(start, bound+1, 2):
            s = w*w + x*x
            if s > n or (w == 0 and x < 0):
                continue
            for y in range(start, bound+1, 2):
                if s+y*y > n:
                    continue
                common = content(w, x, y)
                for z in range(start, bound+1, 2):
                    length = s+y*y+z*z
                    if length > n:
                        continue
                    if gcd(common, abs(z)) != 1:
                        continue

                    a, b, c = 2*s-length, 2*(x*y-w*z), 2*(x*z+w*y)
                    d, e, f = 2*(x*y+w*z), 2*(w*w+y*y)-length, 2*(y*z-w*x)
                    g, h, i = 2*(x*z-w*y), 2*(y*z+w*x), 2*(w*w+z*z)-length
                    u = abs(a)+abs(b)+abs(c)
                    v = abs(d)+abs(e)+abs(f)
                    t = abs(g)+abs(h)+abs(i)
                    copies = n//max(u, v, t)
                    if copies == 0:
                        continue
                    edge_sum = content(a, d, g)+content(b, e, h)+content(c, f, i)
                    for k in range(1, copies+1):
                        side = k*length
                        points = side**3 + (side+1)*k*edge_sum + 1
                        ways = (n+1-k*u)*(n+1-k*v)*(n+1-k*t)
                        total = (total + (ways % MOD)*(points % MOD)) % MOD
    return total


if __name__ == "__main__":
    print(solve(5000))
