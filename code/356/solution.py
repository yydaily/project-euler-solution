MOD = 10**8


def trace(n, exponent):
    # Reduce x^exponent modulo x^3 - a*x^2 + n.
    a = (1 << n) % MOD

    def multiply(u, v):
        w = [0] * 5
        for i in range(3):
            for j in range(3):
                w[i + j] += u[i] * v[j]
        for i in (4, 3):
            w[i - 1] += a * w[i]
            w[i - 3] -= n * w[i]
        return [x % MOD for x in w[:3]]

    result, base = [1, 0, 0], [0, 1, 0]
    while exponent:
        if exponent & 1:
            result = multiply(result, base)
        base = multiply(base, base)
        exponent //= 2
    return (3 * result[0] + a * result[1] + a*a * result[2]) % MOD


if __name__ == "__main__":
    print(sum(trace(n, 987654321) - 1 for n in range(1, 31)) % MOD)
