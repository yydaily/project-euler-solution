from math import isqrt, lcm


def partition(a, b, c):
    # Convergent p/q of 1/sqrt(c).
    root = t = isqrt(c)
    m, d, p, q, u, v = 0, 1, 0, 1, 0, 1
    while t * q + u <= 10**14:
        q, u = t * q + u, q
        p, v = t * p + v, p
        m = d * t - m
        d = (c - m * m) // d
        if not d:
            break
        t = (root + m) // d

    n, x = a * b * q, b * q
    y = x + a * q
    z = y + p * a * b
    # Count intervals in each of the four blocks without sorting.
    counts = [1] * 4
    for start in (n - z, n - z + x, n - z + y):
        i = start
        while i != x and i != y and i != z:
            if i < x:
                counts[0] += 1
                i = n - z + x - i
            elif i < y:
                counts[1] += 1
                i = n - z + x + y - i
            elif i < z:
                counts[2] += 1
                i = n + y - i
            else:
                counts[3] += 1
                i -= z
    assert not d or (2 * sum(counts) + 4) * a * b < q
    return counts


def first_shift(sign, block, prefix, r):
    size = len(sign)
    j = 0
    for i in range(1 if r == 0 else 0, 2 * size):
        bit = sign[i % size] ^ (block[i % size] < r)
        while j and sign[j] != bit:
            j = prefix[j - 1]
        if sign[j] == bit:
            j += 1
        if j == size:
            return i + 1 - size
    return -1


def flips(a, b, c):
    x, dy, dz, rest = partition(a, b, c)
    y, z = x + dy, x + dy + dz
    seen = bytearray(z + rest)
    step, times = 1, [0, 0, 0]
    for start in range(len(seen)):
        if seen[start]:
            continue
        i, parity = start, 0
        sign, block = bytearray(), bytearray()
        while True:
            seen[i] = 1
            sign.append(parity)
            parity ^= i < z
            if i < x:
                block.append(0)
                i = rest + x - 1 - i
            elif i < y:
                block.append(1)
                i = rest + x + y - 1 - i
            elif i < z:
                block.append(2)
                i = rest + y + z - 1 - i
            else:
                block.append(3)
                i -= z
            if i == start and not parity:
                break

        prefix = [0] * len(sign)
        for i in range(1, len(sign)):
            j = prefix[i - 1]
            while j and sign[i] != sign[j]:
                j = prefix[j - 1]
            prefix[i] = j + (sign[i] == sign[j])

        # A cyclic period must tile the whole word.
        period = len(sign) - prefix[-1]
        if len(sign) % period:
            period = len(sign)
        new_step = lcm(step, period)
        for r in (1, 2):
            if times[r] < 0:
                continue
            shift = first_shift(sign, block, prefix, r)
            if shift < 0:
                times[r] = -1
                continue
            k = times[r]
            while k < new_step and k % period != shift:
                k += step
            times[r] = k if k < new_step else -1
        step = new_step
    times[0] = step
    return min(3 * k + r for r, k in enumerate(times) if k >= 0)


def solve(n):
    return sum(flips(a, b, c) for c in range(11, n + 1)
               for b in range(10, c) for a in range(9, b))


if __name__ == "__main__":
    print(solve(53))
