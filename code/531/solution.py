from math import gcd, isqrt


def main():
    start, limit = 1000000, 1005000
    phi = list(range(start, limit))
    rest = phi.copy()
    for p in range(2, isqrt(limit-1)+1):
        for i in range(-start % p, len(phi), p):
            if rest[i] % p:
                continue
            phi[i] -= phi[i] // p
            while rest[i] % p == 0:
                rest[i] //= p
    # At most one prime above the square root can remain.
    for i, r in enumerate(rest):
        if r > 1:
            phi[i] -= phi[i] // r
    total = 0
    for n in range(start, limit):
        for m in range(n + 1, limit):
            common = gcd(n, m)
            difference = phi[m-start] - phi[n-start]
            if difference % common == 0:
                period = m // common
                inverse = pow(n // common, -1, period)
                k = (difference // common) * inverse % period
                total += phi[n-start] + n * k
    print(total)


if __name__ == "__main__":
    main()
