from math import log10, sqrt


def fib(n, mod):
    a, b = 0, 1
    for bit in bin(n)[2:]:
        c = a * (2 * b - a) % mod
        d = (a * a + b * b) % mod
        a, b = (d, (c + d) % mod) if bit == "1" else (c, d)
    return a


def rank(p, primes):
    if p == 5:
        return 5
    r = p - 1 if p % 5 in (1, 4) else p + 1
    rest = r
    for q in primes:
        if q * q > rest:
            break
        if rest % q:
            continue
        while rest % q == 0:
            rest //= q
        while r % q == 0 and fib(r // q, p) == 0:
            r //= q
    if rest > 1 and fib(r // rest, p) == 0:
        r //= rest
    return r


def index(target):
    limit = 160_000_000
    cap = limit // 32  # F_31 < cap
    composite = bytearray(cap + 1)
    excluded = bytearray(limit + 1)
    primes = []
    for p in range(2, cap + 1):
        if composite[p]:
            continue
        if p * p <= cap + 1:
            primes.append(p)
            composite[p*p::p] = bytes([1]) * (cap // p - p + 1)
        step = p * rank(p, primes)
        if step <= limit:
            excluded[step::step] = bytes([1]) * (limit // step)

    # Locate the requested zero in blocks, then scan just one block.
    for start in range(1, limit + 1, 100_000):
        end = min(start + 100_000, limit + 1)
        count = excluded.count(0, start, end)
        if target <= count:
            for i in range(start, end):
                target -= 1 - excluded[i]
                if target == 0:
                    return i
        target -= count
    raise ValueError("Increase the index bound")


def format_term(n):
    x = n * log10((1 + sqrt(5)) / 2) - log10(sqrt(5))
    return f"{fib(n, 10**16):016d},{10**(x - int(x)):.1f}e{int(x)}"


if __name__ == "__main__":
    print(format_term(index(100_000_000)))
