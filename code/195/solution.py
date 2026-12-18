from math import isqrt


def count(radius):
    limit = isqrt(12 * radius * radius)
    root = isqrt(limit)
    mu = [0] * (root + 1)
    mu[1] = 1
    for d in range(1, root + 1):
        for multiple in range(2 * d, root + 1, d):
            mu[multiple] -= mu[d]

    # Apply inclusion-exclusion to the common divisor d of u = d*i, v = d*j.
    total = 0
    for d in range(1, root + 1):
        if not mu[d]:
            continue
        bound = limit // (d * d)
        subtotal = 0
        for i in range(1, isqrt(bound) + 1):
            maximum = bound // i
            lo = i + 1
            while lo <= maximum:
                # All j in this block allow the same upper bound on the scale.
                q = maximum // lo
                hi = maximum // q
                size = hi - lo + 1
                same = size if d % 3 == 0 else (hi - i) // 3 - (lo - 1 - i) // 3
                subtotal += same * q + (size - same) * (q // 3)
                lo = hi + 1
        total += mu[d] * subtotal
    return total


if __name__ == "__main__":
    print(count(1053779))
