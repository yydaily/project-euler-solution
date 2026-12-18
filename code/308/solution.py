from math import isqrt


def iterations(target):
    limit = 128
    while True:
        spf = list(range(limit + 1))
        for p in range(2, isqrt(limit) + 1):
            if spf[p] == p:
                for i in range(p*p, limit + 1, p):
                    if spf[i] == i:
                        spf[i] = p
        if sum(spf[i] == i for i in range(2, limit + 1)) >= target:
            break
        limit *= 2

    total = 0
    for n in range(2, limit + 1):
        last = n // spf[n]
        # Setup, failed divisors, successful divisor, leftover factors of 7.
        total += 3*n - 1 + (n - 1 - last) * (6*n + 2) + 4*n + 2 + last - 1
        # Each test contributes another 2 * floor(n/d). Group equal quotients.
        d = last
        while d < n:
            q = n // d
            end = min(n - 1, n // q)
            total += 2 * q * (end - d + 1)
            d = end + 1
        if last == 1:
            target -= 1
            if not target:
                return total


if __name__ == "__main__":
    print(iterations(10001))
