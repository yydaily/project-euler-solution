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
    value = 1
    for i in range(1, 2*n + 1):
        value = value * i % MOD
        fac[i] = value
    value = inv[n] = pow(fac[n], -1, MOD)
    for i in range(n, 0, -1):
        value = value * i % MOD
        inv[i-1] = value

    def ways(x, y):
        return fac[x+y] * inv[x] * inv[y] % MOD

    first = []
    answer = ways(n, n)
    for x, y in obstacles(n):
        count = ways(x, y)
        for a, b, weight in first:
            if b > y:
                continue
            # Both reflections have the same number of remaining steps.
            factors = inv[x-a] * inv[y-b]
            if b <= x:
                factors += inv[x-b] * inv[y-a]
            count -= weight * fac[x+y-a-b] * factors
        count %= MOD
        first.append((x, y, count))
        answer -= 2 * count * ways(n-x, n-y)
    return answer % MOD


if __name__ == "__main__":
    print(paths(10**7))
