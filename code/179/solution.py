from array import array


def count(limit):
    divisors = array('H', [0]) * (limit + 1)
    primes = []
    divisors[1] = 1
    total = 0
    for n in range(2, limit + 1):
        if not divisors[n]:
            if n * n <= limit:
                primes.append(n)
            divisors[n] = 2
        if divisors[n] == divisors[n - 1]:
            total += 1
        for p in primes:
            product = n * p
            if product > limit:
                break
            if n % p == 0:
                # The counts at n/p, n, n*p form an arithmetic progression.
                divisors[product] = 2 * divisors[n] - divisors[n // p]
                break
            divisors[product] = divisors[n] * 2
    return total


if __name__ == "__main__":
    print(count(10**7))
