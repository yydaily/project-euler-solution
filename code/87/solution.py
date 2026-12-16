from math import isqrt


def count_sums(limit):
    if limit <= 28:
        return 0
    root = isqrt(limit - 1)
    composite = bytearray(root + 1)
    primes = []
    for p in range(2, root + 1):
        if not composite[p]:
            primes.append(p)
            for multiple in range(p * p, root + 1, p):
                composite[multiple] = 1

    squares = [p * p for p in primes]
    cubes = [p**3 for p in primes if p**3 < limit]
    fourths = [p**4 for p in primes if p**4 < limit]
    seen = bytearray((limit + 7) // 8)
    count = 0
    for fourth in fourths:
        for cube in cubes:
            base = fourth + cube
            if base + squares[0] >= limit:
                break
            for square in squares:
                value = base + square
                if value >= limit:
                    break
                index, bit = divmod(value, 8)
                mask = 1 << bit
                if not seen[index] & mask:
                    seen[index] |= mask
                    count += 1
    return count


if __name__ == "__main__":
    print(count_sums(50_000_000))
