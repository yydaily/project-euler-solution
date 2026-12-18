from math import isqrt


def multiples(d, low, high):
    first = low // d + 1
    last = high // d
    return d * ((first + last) * (last - first + 1) // 2)


def solve(limit):
    # Bertrand's postulate guarantees a prime beyond sqrt(limit) in this sieve.
    bound = 2 * isqrt(limit)
    prime = bytearray([1]) * (bound + 1)
    for p in range(2, isqrt(bound) + 1):
        if prime[p]:
            prime[p * p::p] = bytes((bound - p * p) // p + 1)

    total = 0
    p = 2
    for q in range(3, bound + 1, 2):
        if not prime[q]:
            continue
        low = p * p
        high = min(limit, q * q - 1)
        total += multiples(p, low, high) + multiples(q, low, high)
        if p * q <= high:
            total -= 2 * p * q
        if q * q > limit:
            break
        p = q
    return total


if __name__ == "__main__":
    print(solve(999_966_663_333))
