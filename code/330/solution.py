def residue(n, p):
    # F(n) = n!. Only the first n mod p + 1 falling factorials survive.
    factorial = 1
    for i in range(1, min(n, p) + 1):
        factorial = factorial * i % p
    # Evaluate both polynomial sums by Horner's rule.
    r = n % p
    result = 0
    for k in range(p):
        falling = value = 1
        for i in range(r):
            falling = falling * (n - i) % p
            value = (value * k + falling) % p
        result = (2 * result + value * pow(k, n - r, p)) % p
    return (factorial - result) % p


def solve(n):
    result, modulus = 0, 1
    for p in (7, 11, 73, 101, 137):
        delta = (residue(n, p) - result) * pow(modulus, -1, p) % p
        result += delta * modulus
        modulus *= p
    return result


if __name__ == "__main__":
    print(solve(10**9))
