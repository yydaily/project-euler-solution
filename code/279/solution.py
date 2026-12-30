from math import isqrt


def count_row(m, budget, eligible, obtuse=False):
    # The perimeter increases with n, so equal integer quotients form intervals.
    total = 0
    n = 1
    while n < m:
        p = (m + n) * (2 * m + n if obtuse else m)
        copies = budget // p
        if not copies:
            break
        cap = budget // copies
        last = (isqrt(m * m + 4 * cap) - 3 * m) // 2 if obtuse else cap // m - m
        end = min(last + 1, m)
        total += copies * eligible.count(1, n, end)
        n = end
    return total


def solve(limit):
    bound = isqrt(limit)
    factor = [0] * (bound + 1)
    for p in range(2, bound + 1):
        if not factor[p]:
            for m in range(p, bound + 1, p):
                factor[m] = p

    total = limit // 3  # Equilateral triangles.
    for m in range(2, bound + 1):
        coprime = bytearray([1]) * m
        value = m
        while value > 1:
            p = factor[value]
            coprime[::p] = bytes(m // p)
            while value % p == 0:
                value //= p

        # 60 degrees: split by whether the perimeter reduces by a factor of 3.
        same = bytearray(m)
        same[m % 3::3] = coprime[m % 3::3]
        total += count_row(m, limit, same)
        if 2 * m * m >= limit:
            continue
        different = coprime.copy()
        different[m % 3::3] = bytes(m // 3)
        total += count_row(m, limit // 3, different)

        # 120 degrees uses different residues, 90 degrees opposite parity.
        total += count_row(m, limit, different, obtuse=True)
        coprime[m % 2::2] = bytes(m // 2)
        total += count_row(m, limit // 2, coprime)
    return total


if __name__ == "__main__":
    print(solve(10**8))
