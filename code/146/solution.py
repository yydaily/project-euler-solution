from math import isqrt


REQUIRED = (1, 3, 7, 9, 13, 27)
GAPS = (5, 11, 15, 17, 19, 21, 23, 25)
PRIMES = (2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37,
          41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97)


def is_prime(n):
    # All inputs are odd and >= 101. The first 12 prime bases cover 64 bits.
    d = n - 1
    s = 0
    while d % 2 == 0:
        d //= 2
        s += 1
    for base in PRIMES[:12]:
        x = pow(base, d, n)
        if x == 1 or x == n - 1:
            continue
        for _ in range(s - 1):
            x = x * x % n
            if x == n - 1:
                break
        else:
            return False
    return True


def solve(limit):
    size = (limit + 9) // 10
    total = 0
    # For n = 10k, the tests modulo 3 and 7 leave four classes k = r + 21j.
    for r in (1, 8, 13, 20):
        if r >= size:
            break
        length = (size - 1 - r) // 21 + 1
        blocked = bytearray(length)
        for p in range(11, 1000, 2):
            if any(p % d == 0 for d in range(3, isqrt(p) + 1, 2)):
                continue
            forbidden = {-offset % p for offset in REQUIRED}
            for j in range(p):
                k = (r + 21 * j) % p
                if 100 * k * k % p in forbidden:
                    blocked[j::p] = b'\x01' * ((length - 1 - j) // p + 1)

        if r == 1:
            # For n = 10, a required prime may equal the sieve prime.
            blocked[0] = 0
        j = blocked.find(0)
        while j != -1:
            n = 10 * (r + 21 * j)
            square = n * n
            if all(is_prime(square + i) for i in REQUIRED) and not any(
                is_prime(square + i) for i in GAPS
            ):
                total += n
            j = blocked.find(0, j + 1)
    return total


print(solve(150_000_000))
