from math import isqrt, log


def solve(base, exponent):
    limit = exponent*log(base)
    bound = int(limit/log(2))+1
    sieve = bytearray([1])*((bound+1)//2)
    sieve[0] = 0
    for p in range(3, isqrt(bound)+1, 2):
        if sieve[p//2]:
            sieve[p*p//2::p] = bytes((bound-p*p)//(2*p)+1)

    # Count odd primes in (p, q] without storing a list of primes.
    total = 0
    p = 2
    q = 2*sieve.rfind(b'\x01')+1
    remaining = sieve.count(1)
    while remaining:
        log_p = log(p)
        # Larger q are impossible even without the positive p*log(q).
        end = int(limit/log_p)//2+1
        if q//2 >= end:
            remaining -= sieve.count(1, end, q//2+1)
            q = 2*sieve.rfind(b'\x01', 0, end)+1
        while remaining and q*log_p + p*log(q) > limit:
            q = 2*sieve.rfind(b'\x01', 0, q//2)+1
            remaining -= 1
        if not remaining:
            break
        total += remaining
        p = 2*sieve.find(b'\x01', 1 if p == 2 else p//2+1)+1
        remaining -= 1
    return total


if __name__ == "__main__":
    print(solve(800800, 800800))
