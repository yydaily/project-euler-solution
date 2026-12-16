from math import isqrt


def is_prime(n):
    return all(n % d for d in range(2, isqrt(n) + 1))


def maximum_totient_ratio(limit):
    # Each new prime p multiplies n/phi(n) by p/(p-1), largest for small p.
    product = 1
    p = 2
    while product * p <= limit:
        if is_prime(p):
            product *= p
        p += 1
    return product


if __name__ == "__main__":
    print(maximum_totient_ratio(1_000_000))
