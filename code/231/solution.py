from math import isqrt


def factor_sum(n, k):
    # Index i represents the odd number 2*i + 1.
    prime = bytearray([1]) * ((n + 1) // 2)
    for p in range(3, isqrt(n) + 1, 2):
        if prime[p // 2]:
            start = p * p // 2
            prime[start::p] = bytes((len(prime) - 1 - start) // p + 1)

    total = 0
    p = 2
    while p <= n:
        power = p
        while power <= n:
            total += p * (n // power - k // power - (n - k) // power)
            power *= p
        index = prime.find(b'\1', (p + 1) // 2)
        if index < 0:
            break
        p = 2 * index + 1
    return total


if __name__ == "__main__":
    print(factor_sum(20_000_000, 15_000_000))
