from collections import Counter
from math import comb, gcd, isqrt

MOD = 10**9+7


def field(n):
    p = n+1
    while p <= 32 or any(p % i == 0 for i in range(2, isqrt(p)+1)):
        p += n
    roots = [x for x in range(2, p) if pow(x, n, p) == 1
             and all(pow(x, j, p) != 1 for j in range(1, n) if n % j == 0)]
    return p, [[pow(x, j, p) for j in range(n)] for x in roots]


def intersections(n):
    p, powers = field(n)
    # Inverse roots give the same grouping of chords.
    powers = [z for z in powers if z[1] < z[-1]]
    incidence = Counter()
    for d in range(2, n//2+1):
        factor = [[(1-z[i])*pow(z[d]-z[i], -1, p) % p for z in powers]
                  if i != d else [] for i in range(n)]
        groups = Counter(tuple(a*b % p for a, b in zip(factor[i], factor[j]))
                         for i in range(1, d) for j in range(d+1, n))
        copies = n//2 if 2*d == n else n
        for count in groups.values():
            incidence[count+1] += copies
    return incidence


def total(n):
    fact = [1]
    for i in range(1, n):
        fact.append(fact[-1]*i % MOD)
    result = 0
    for k, hits in intersections(n).items():
        assert hits % k == 0
        weight = sum((-1)**s*(s-1)*comb(k, s)*2**(s-1)*fact[n-s-1]
                     for s in range(2, k+1))
        result += hits//k*weight
    return result % MOD


def solve():
    return sum(total(n) for n in range(3, 61)) % MOD


if __name__ == "__main__":
    print(solve())
