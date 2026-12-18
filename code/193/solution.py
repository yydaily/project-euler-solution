from math import isqrt


def count(n):
    cutoff = min(1 << 20, isqrt(n))
    prefix = [0] * (cutoff + 1)
    prefix[1] = 1
    # Sum of mu over the divisors of any integer > 1 is zero.
    for d in range(1, cutoff // 2 + 1):
        value = prefix[d]
        if value:
            for multiple in range(2 * d, cutoff + 1, d):
                prefix[multiple] -= value

    total = 0
    for d in range(1, cutoff + 1):
        total += prefix[d] * (n // (d * d))
        prefix[d] += prefix[d - 1]

    # large[i] = M(floor(sqrt(n/i))), where M is the prefix sum of mu.
    last = n // (cutoff + 1)**2
    large = [0] * (last + 1)
    for i in range(last, 0, -1):
        x = isqrt(n // i)
        value, j = 1, 2
        while j <= x:
            q = x // j
            end = x // q
            subtotal = prefix[q] if q <= cutoff else large[i * j * j]
            value -= (end - j + 1) * subtotal
            j = end + 1
        large[i] = value
        total += value - prefix[cutoff]
    return total


if __name__ == "__main__":
    print(count((1 << 50) - 1))
