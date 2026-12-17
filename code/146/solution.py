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
    # n = 10k. Sieve k by the forbidden residues of each required offset.
    size = (limit + 9) // 10
    blocked = bytearray(size)
    for p in PRIMES:
        for r in range(p):
            if any((100 * r * r + offset) % p == 0 for offset in REQUIRED):
                blocked[r::p] = b'\x01' * ((size - 1 - r) // p + 1)

    total = 0
    for k in range(1, size):
        if blocked[k]:
            continue
        n = 10 * k
        square = n * n
        if all(is_prime(square + i) for i in REQUIRED) and not any(
            is_prime(square + i) for i in GAPS
        ):
            total += n
    return total


print(solve(150_000_000))
