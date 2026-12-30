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
    steps = []
    primes = []
    for p in range(2, cap + 1):
        if composite[p]:
            continue
        if p * p <= cap + 1:
            primes.append(p)
            composite[p*p::p] = bytes([1]) * (cap // p - p + 1)
        step = p * rank(p, primes)
        if step <= limit:
            steps.append(step)

    # Each segment represents [start, start+size), with offsets from zero.
    block = 2_000_000
    for start in range(1, limit + 1, block):
        size = min(block, limit + 1 - start)
        excluded = bytearray(size)
        for step in steps:
            first = (-start) % step
            if first < size:
                excluded[first::step] = b'\x01' * len(range(first, size, step))
        count = excluded.count(0)
        if target <= count:
            for i, marked in enumerate(excluded):
                target -= 1 - marked
                if target == 0:
                    return start + i
        target -= count
    raise ValueError("Increase the index bound")


def format_term(n):
    x = n * log10((1 + sqrt(5)) / 2) - log10(sqrt(5))
    return f"{fib(n, 10**16):016d},{10**(x - int(x)):.1f}e{int(x)}"


if __name__ == "__main__":
    print(format_term(index(100_000_000)))
