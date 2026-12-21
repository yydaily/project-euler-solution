from math import isqrt

MOD = 10**9 + 7


def windows(length):
    return (length-4)*(length-3)//2 if length >= 5 else 0


def chain(n, y, m, sign):
    x, length = 1, 2
    while m*y + sign*x <= n:
        x, y = y, m*y + sign*x
        length += 1
    return windows(length)


def solve(n):
    limit = isqrt(isqrt(n))
    phi = list(range(limit+1))
    total = windows(n)
    for m in range(2, limit+2):
        if m <= limit:
            if phi[m] == m:
                for i in range(m, limit+1, m):
                    phi[i] -= phi[i]//m
            q = n // m**4
            while q:
                total += phi[m]*q
                q //= m
        total += chain(n, m, m, 1)
        if m >= 3:
            total += chain(n, m, m, -1)
    for y in (2, 3):
        for sign in (-1, 1):
            total += chain(n, y, y-sign, sign)
    # Hybrid prefixes and the end values of eight 5- and two 6-term exceptions.
    q = n // 54
    while q:
        total += 1
        q //= 3
    total += sum(x <= n for x in (6, 9, 9, 12, 16, 20, 48, 60, 9, 16))
    return total % MOD


if __name__ == "__main__":
    print(solve(10**18))
