from math import isqrt


def primes(limit):
    if limit < 2:
        return
    yield 2
    root = isqrt(limit)
    small = [p for p in primes(root) if p != 2]
    block = max(1 << 17, root)
    for low in range(3, limit + 1, 2 * block):
        size = min(block, (limit - low) // 2 + 1)
        sieve = bytearray(b'\x01') * size
        for p in small:
            if p*p >= low + 2*size:
                break
            first = max(p*p, (low + p - 1) // p * p)
            if first % 2 == 0:
                first += p
            i = (first - low) // 2
            if i < size:
                sieve[i::p] = bytes((size - 1 - i) // p + 1)
        i = sieve.find(1)
        while i >= 0:
            yield low + 2*i
            i = sieve.find(1, i + 1)


def solve(n):
    mod = 1_000_000_009
    result = 1
    for p in primes(n):
        square = p*p % mod
        if p <= n // 2:
            exponent = 0
            q = n // p
            while q:
                exponent += q
                q //= p
            square = pow(square, exponent, mod)
        result = result * (1 + square) % mod
    return result


if __name__ == "__main__":
    print(solve(10**8))
