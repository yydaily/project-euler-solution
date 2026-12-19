from array import array
from math import gcd, isqrt

MOD = 1_000_000_007


def obstacles(n):
    # One representative per reflected pair, with x < y.
    root = isqrt(n)
    points = []
    for m in range(2, isqrt(2 * root) + 1):
        for r in range(1 + m % 2, m, 2):
            if gcd(m, r) != 1:
                continue
            a, b = sorted((m*m - r*r, 2*m*r))
            for k in range(1, root // b + 1):
                points.append(((k*a)**2, (k*b)**2))
    return sorted(points)


def paths(n):
    fac = array("I", [1]) * (2*n + 1)
    inv = array("I", [1]) * (n + 1)
    for i in range(1, 2*n + 1):
        fac[i] = fac[i-1] * i % MOD
    inv[n] = pow(fac[n], -1, MOD)
    for i in range(n, 0, -1):
        inv[i-1] = inv[i] * i % MOD

    def ways(x, y):
        return fac[x+y] * inv[x] * inv[y] % MOD

    first = []
    answer = ways(n, n)
    for x, y in obstacles(n):
        count = ways(x, y)
        for a, b, weight in first:
            if b <= y:
                count -= weight * ways(x-a, y-b)
            if b <= x:
                count -= weight * ways(x-b, y-a)
        count %= MOD
        first.append((x, y, count))
        answer -= 2 * count * ways(n-x, n-y)
    return answer % MOD


if __name__ == "__main__":
    print(paths(10**7))
