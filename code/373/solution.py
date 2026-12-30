from math import isqrt


def solve(n):
    composite = bytearray(n + 1)
    for p in range(2, isqrt(n) + 1):
        if not composite[p]:
            composite[p*p::p] = bytes([1]) * ((n - p*p) // p + 1)
    primes = [p for p in range(5, n + 1, 4) if not composite[p]]

    def visit(start, d, pairs, single, equal):
        total = 0
        for i in range(start, len(primes)):
            p = primes[i]
            value = d * p
            if value > n:
                break
            e = 1
            while value <= n:
                # Local differences from exponent e-1 to e.
                h, g = pairs * 6 * e, single * 2
                u = 0 if e % 2 else equal * 2
                count = (2*h - 3*g + 3*u) // 6
                q = n // value
                total += count * value * (q * (q + 1) // 2)
                if q > p:
                    total += visit(i + 1, value, h, g, u)
                value *= p
                e += 1
        return total

    return visit(0, 1, 1, 1, 1)


if __name__ == "__main__":
    print(solve(10**7))
