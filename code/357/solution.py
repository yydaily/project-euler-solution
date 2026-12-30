from math import isqrt


def solve(limit):
    # Index i stores primality of 2*i+1.
    prime = bytearray(b"\x01") * (limit // 2 + 1)
    prime[0] = 0
    small = []
    for p in range(3, isqrt(limit + 1) + 1, 2):
        if prime[p // 2]:
            small.append(p)
            start = p*p // 2
            prime[start::p] = bytes((len(prime) - 1 - start) // p + 1)

    def valid(n):
        rest = n // 2
        divisors = [1]
        for p in small:
            if p*p > rest:
                break
            if rest % p:
                continue
            rest //= p
            if rest % p == 0 or not prime[(p + n // p) // 2]:
                return False
            divisors += [d * p for d in divisors]
            # The odd sieve can recognize the last prime factor immediately.
            if prime[rest // 2]:
                break
        if rest > 1:
            divisors += [d * rest for d in divisors]
        # Every divisor pair has exactly one odd member.
        return all(prime[(d + n // d) // 2] for d in divisors)

    # For prime m, the checks at divisors 1 and 2 cover both factor pairs.
    return 1 + sum(2*m for m in range(1, limit // 2 + 1, 2)
                   if prime[m] and prime[m // 2 + 1]
                   and (m == 1 or prime[m // 2] or valid(2*m)))


if __name__ == "__main__":
    print(solve(100000000))
