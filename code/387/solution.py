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
    # These seven Miller-Rabin bases are deterministic below 341550071728321.
    bases = (2, 3, 5, 7, 11, 13, 17)
    cutoff = 341_550_071_728_321
    primes = primes_to(isqrt(limit - 1)) if limit > cutoff else ()

    def prime(x):
        if x < 2:
            return False
        for p in bases:
            if x % p == 0:
                return x == p
        if x >= cutoff:
            bound = isqrt(x)
            for p in primes:
                if p > bound:
                    break
                if x % p == 0:
                    return False
            return True

        d = x - 1
        shifts = 0
        while d % 2 == 0:
            d //= 2
            shifts += 1
        for p in bases:
            y = pow(p, d, x)
            if y == 1 or y == x - 1:
                continue
            for _ in range(shifts - 1):
                y = y*y % x
                if y == x - 1:
                    break
            else:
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
