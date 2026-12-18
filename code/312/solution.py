def phi(n):
    result = n
    for p in (2, 3, 13):
        if n % p == 0:
            result -= result // p
    return result


def cycles(depth, mod):
    if depth == 0:
        return 10000 % mod
    period = phi(mod)
    inner = phi(2 * period)
    # Lift past the prime-power thresholds, including for non-coprime bases.
    height = (cycles(depth - 1, inner) - 2) % inner + inner
    # Retain an extra factor of two before dividing the exponent by two.
    e = pow(3, height, 2 * period) + 4 * period
    return pow(2, e, mod) * pow(3, (e - 3) // 2, mod) % mod


if __name__ == "__main__":
    print(cycles(3, 13**8))
