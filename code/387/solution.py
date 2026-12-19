from math import isqrt


def primes_to(n):
    flags = bytearray(b"\x01") * ((n+1)//2)
    for p in range(3, isqrt(n)+1, 2):
        if flags[p//2]:
            start = p*p//2
            flags[start::p] = bytes((len(flags)-1-start)//p + 1)
    i = flags.find(b"\x01", 1)
    primes = [2]
    while i > 0:
        primes.append(2*i+1)
        i = flags.find(b"\x01", i+1)
    return primes


def solve(limit):
    primes = primes_to(isqrt(limit-1))

    def prime(x):
        if x < 2:
            return False
        bound = isqrt(x)
        for p in primes:
            if p > bound:
                break
            if x % p == 0:
                return False
        return True

    def visit(x, digits):
        total = 0
        base = 10*x
        if prime(x//digits):
            for d in (1, 3, 7, 9):
                if base+d < limit and (digits+d) % 3 and prime(base+d):
                    total += base+d
        # Each longer prefix must itself be Harshad and leave room for a final digit.
        for d in range(10):
            child = base+d
            if 10*child >= limit:
                break
            if child % (digits+d) == 0:
                total += visit(child, digits+d)
        return total

    return sum(visit(x, x) for x in range(1, 10))


if __name__ == "__main__":
    print(solve(10**14))
