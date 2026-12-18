def residue(n, p):
    # F(n) = n!. Only the first n mod p + 1 falling factorials survive.
    factorial = 1
    for i in range(1, min(n, p) + 1):
        factorial = factorial * i % p
    result = factorial
    for k in range(p):
        falling = 1
        value = 0
        for i in range(n % p + 1):
            value += falling * pow(k, n - i, p)
            falling = falling * (n - i) % p
        result -= pow(2, p - 1 - k, p) * value
    return result % p


def solve(n):
    result, modulus = 0, 1
    for p in (7, 11, 73, 101, 137):
        delta = (residue(n, p) - result) * pow(modulus, -1, p) % p
        result += delta * modulus
        modulus *= p
    return result


if __name__ == "__main__":
    print(solve(10**9))
