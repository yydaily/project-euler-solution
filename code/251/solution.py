from math import gcd, isqrt


def divisors(n, primes):
    values = [1]
    for p in primes:
        if p * p > n:
            break
        if n % p == 0:
            base = values[:]
            power = 1
            while n % p == 0:
                n //= p
                power *= p
                values.extend(v * power for v in base)
    if n > 1:
        values += [v * n for v in values]
    return values


def solve(limit):
    if limit < 5:
        return 0
    budget = limit + 1
    # AM-GM on b/2, b/2, c gives b+c >= 3*t.
    primes = []
    for p in range(2, isqrt(budget // 6) + 1):
        if all(p % q for q in range(2, isqrt(p) + 1)):
            primes.append(p)

    count = 0
    for d in range(1, isqrt((8 * (budget // 6) - 3) // 5) + 1, 2):
        square = d * d
        # Write b/t = d/e in lowest terms, t = e*h.
        if d < 101:
            for e in range(1, isqrt(limit // 5) + 1):
                if gcd(d, e) != 1:
                    continue
                high = (budget * square + 3 * e * e) // ((3 * e + d) * square + 8 * e**3)
                if high:
                    first = (3 * pow(8 * e, -1, square) - 1) % square + 1
                    count += (high + square - first) // square
        else:
            # q = (8*t - 3)/d^2 is 5 modulo 8.
            for q in range(5, (8 * (budget // 6) - 3) // square + 1, 8):
                t = (q * square + 3) // 8
                for e in divisors(t, primes):
                    if gcd(e, d) == 1 and 3 * t + t // e * d + q * e * e <= budget:
                        count += 1
    return count


if __name__ == "__main__":
    print(solve(110_000_000))
