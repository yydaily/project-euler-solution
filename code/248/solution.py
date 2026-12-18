from math import factorial, isqrt
from functools import lru_cache

TARGET = factorial(13)


def prime(n):
    if n % 2 == 0:
        return n == 2
    return all(n % p for p in range(3, isqrt(n) + 1, 2))


def solutions():
    divisors = []
    for d in range(1, isqrt(TARGET) + 1):
        if TARGET % d == 0:
            divisors.append(d)
            if d != TARGET // d:
                divisors.append(TARGET // d)
    primes = sorted(d + 1 for d in divisors if prime(d + 1))

    @lru_cache(None)
    def candidates(rem):
        # The largest remaining prime factor of n must cover this factor of rem.
        largest = max(q for q in (2, 3, 5, 7, 11, 13) if rem % q == 0)
        return [p for p in primes if p >= largest and rem % (p - 1) == 0]

    def search(rem, bound, value):
        if rem == 1:
            answers.append(value)
            if bound > 2:  # phi(2) = 1
                answers.append(2 * value)
            return
        for p in candidates(rem):
            if p >= bound:
                break
            rest = rem // (p - 1)
            product = value * p
            while True:
                search(rest, p, product)
                if rest % p:
                    break
                rest //= p
                product *= p

    answers = []
    search(TARGET, TARGET + 2, 1)
    answers.sort()
    return answers


if __name__ == "__main__":
    print(solutions()[149_999])
