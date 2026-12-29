from math import isqrt


def primes_up_to(limit):
    sieve = bytearray([1]) * (limit + 1)
    for p in range(2, isqrt(limit) + 1):
        if sieve[p]:
            sieve[p * p::p] = bytes((limit - p * p) // p + 1)
    return [p for p in range(2, limit + 1) if sieve[p]]


def solve(length):
    primes = primes_up_to(isqrt(10**length - 1))

    def is_prime(n):
        limit = isqrt(n)
        for p in primes:
            if p > limit:
                break
            if n % p == 0:
                return False
        return n >= 2

    def search(d, left, changes, prefix):
        if not left:
            return prefix if is_prime(prefix) else 0
        reserved = int(left > 1 and d not in (1, 3, 7, 9))
        total = 0
        for digit in range(0 if prefix else 1, 10):
            if left == 1 and prefix and digit not in (1, 3, 7, 9):
                continue
            remaining = changes - (digit != d)
            if reserved <= remaining < left:
                total += search(d, left - 1, remaining, 10 * prefix + digit)
        return total

    answer = 0
    for d in range(10):
        for changes in range(length + 1):
            total = search(d, length, changes, 0)
            if total:
                answer += total
                break
    return answer


if __name__ == "__main__":
    print(solve(10))
