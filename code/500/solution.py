from math import isqrt

MOD = 500500507


def solve(count):
    limit = 16*count
    candidate = bytearray([1])*(limit+1)
    for p in range(2, isqrt(limit)+1):
        if candidate[p]:
            candidate[p*p::p] = bytes((limit-p*p)//p+1)

    # Visit primes in reverse so newly marked powers are never used as bases.
    for p in range(isqrt(limit), 1, -1):
        if candidate[p]:
            power = p*p
            while power <= limit:
                candidate[power] = 1
                power *= power

    result, pos = 1, 1
    for _ in range(count):
        pos = candidate.find(b"\x01", pos+1)
        if pos == -1:
            raise ValueError("sieve bound too small")
        result = result*pos % MOD
    return result


if __name__ == "__main__":
    print(solve(500500))
