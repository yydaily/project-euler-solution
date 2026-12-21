from math import isqrt, log


def solve(base, exponent):
    limit = exponent*log(base)
    bound = int(limit/log(2))+1
    sieve = bytearray([1])*(bound+1)
    for p in range(2, isqrt(bound)+1):
        if sieve[p]:
            sieve[p*p::p] = bytes((bound-p*p)//p+1)
    primes = [2] + [p for p in range(3, bound+1, 2) if sieve[p]]

    total = 0
    j = len(primes)-1
    for i, p in enumerate(primes):
        if i >= j:
            break
        log_p = log(p)
        while j > i and primes[j]*log_p + p*log(primes[j]) > limit:
            j -= 1
        total += j-i
    return total


if __name__ == "__main__":
    print(solve(800800, 800800))
