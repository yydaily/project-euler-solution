from math import prod

# 3**15 exceeds twice the required number of solutions.
FACTORS = (2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47)


def least_n(limit):
    if 3 ** len(FACTORS) <= 2 * limit:
        raise ValueError("Need more primes for this limit")
    best = prod(FACTORS)

    def search(index, max_exp, n, divisors):
        nonlocal best
        if divisors > 2 * limit:
            best = n
            return
        if index == len(FACTORS):
            return
        p = FACTORS[index]
        # Each additional prime factor costs at least p and at most triples the count.
        budget = (best - 1) // n
        possible = divisors
        while possible <= 2 * limit:
            budget //= p
            if not budget:
                return
            possible *= 3

        for exponent in range(1, max_exp + 1):
            n *= p
            if n >= best:
                break
            search(index + 1, exponent, n, divisors * (2 * exponent + 1))

    search(0, best.bit_length() - 1, 1, 1)
    return best


if __name__ == "__main__":
    print(least_n(4000000))
