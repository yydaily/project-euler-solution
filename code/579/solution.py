from math import gcd
from numba import njit

MOD = 10**9


@njit
def content(a, b, c):
    return gcd(gcd(abs(a), abs(b)), abs(c))


@njit
def contribution(n, w, x, y, z, length):
    s = w*w+x*x
    a, b, c = 2*s-length, 2*(x*y-w*z), 2*(x*z+w*y)
    d, e, f = 2*(x*y+w*z), 2*(w*w+y*y)-length, 2*(y*z-w*x)
    g, h, i = 2*(x*z-w*y), 2*(y*z+w*x), 2*(w*w+z*z)-length
    u = abs(a)+abs(b)+abs(c)
    v = abs(d)+abs(e)+abs(f)
    t = abs(g)+abs(h)+abs(i)
    copies = n//max(u, v, t)
    if copies == 0:
        return 0
    edge_sum = content(a, d, g)+content(b, e, h)+content(c, f, i)
    total = 0
    for k in range(1, copies+1):
        side = k*length
        points = side**3 + (side+1)*k*edge_sum + 1
        ways = (n+1-k*u)*(n+1-k*v)*(n+1-k*t)
        total = (total + (ways % MOD)*(points % MOD)) % MOD
    return total


@njit
def solve(n):
    total = 0
    bound = int(n**0.5)
    for w in range(bound+1):
        for x in range((w+1) % 2, bound+1, 2):
            for y in range(x, bound+1, 2):
                s = w*w+x*x+y*y
                if s+y*y > n:
                    break
                common = content(w, x, y)
                for z in range(y, bound+1, 2):
                    length = s+z*z
                    if length > n:
                        break
                    if gcd(common, z) != 1:
                        continue

                    # Proper signed permutations fix the contribution.
                    weight = 1 if x == z else 3 if x == y or y == z else 6
                    weight <<= (x > 0) + (y > 0) + (z > 0)
                    value = contribution(n, w, x, y, z, length)
                    if w == 0:
                        weight //= 2
                    elif 0 < x < y < z:
                        weight //= 2
                        value += contribution(n, w, x, y, -z, length)
                    total = (total + weight*value) % MOD
    return total


if __name__ == "__main__":
    print(solve(5000))
