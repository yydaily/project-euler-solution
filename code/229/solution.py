from math import gcd, isqrt


def square_count(root):
    # A rational point on X^2 + kY^2 = 1 gives all multiples of its denominator.
    valid = bytearray([1]) * (root + 1)
    valid[0] = 0
    for k in (1, 2, 3, 7):
        seen = bytearray(root + 1)
        bound = 2 * k * root
        for v in range(1, isqrt(bound // k) + 1):
            kvv = k * v * v
            for u in range(1, isqrt(bound - kvv) + 1):
                if u * u == kvv or gcd(u, v) != 1:
                    continue
                den = u * u + kvv
                step = den // gcd(den, gcd(abs(u * u - kvv), 2 * u * v))
                if step <= root and not seen[step]:
                    seen[step::step] = b'\1' * (root // step)
        for i in range(1, root + 1):
            valid[i] &= seen[i]
    return sum(valid)


def solve(limit):
    root = isqrt(limit)
    total = square_count(root)
    residues = (1, 25, 121)
    prime = bytearray([1]) * (root + 1)
    factors = []
    for p in range(2, root + 1):
        if not prime[p]:
            continue
        if p * p <= root:
            prime[p * p::p] = bytes((root - p * p) // p + 1)
        if 168 % p:
            # Remove bad primes entirely, and repeated good primes.
            step = p * p if p % 168 in residues else p
            factors.append((step, pow(168, -1, step)))

    for r in residues:
        size = (limit - r) // 168 + 1
        keep = bytearray([1]) * size
        for step, inverse in factors:
            start = (-r * inverse) % step
            if start < size:
                keep[start::step] = bytes((size - 1 - start) // step + 1)
        if r == 1:
            keep[0] = 0  # Perfect squares were counted separately.
        i = keep.find(b'\1')
        while i >= 0:
            total += isqrt(limit // (168 * i + r))
            i = keep.find(b'\1', i + 1)
    return total


if __name__ == "__main__":
    print(solve(2_000_000_000))
