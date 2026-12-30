from math import isqrt


def solve(limit):
    bound = isqrt(2 * limit)
    composite = bytearray(bound + 1)
    primes = []
    for n in range(2, bound + 1):
        if not composite[n]:
            primes.append(n)
            for multiple in range(n * n, bound + 1, n):
                composite[multiple] = 1

    def prime(n):
        for p in primes:
            if p * p > n:
                break
            if n % p == 0:
                return False
        return True

    offsets = set()

    def visit(value, index):
        # A small limit may exhaust the table before the next product test.
        if index == len(primes):
            return
        p = primes[index]
        while value * p < limit:
            value *= p
            offset = 3
            while not prime(value + offset):
                offset += 2
            offsets.add(offset)
            visit(value, index + 1)

    visit(1, 0)
    return sum(offsets)


if __name__ == "__main__":
    print(solve(10**9))
