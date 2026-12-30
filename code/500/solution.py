from math import isqrt

MOD = 500500507


def solve(count):
    limit = 16*count
    # Index i represents the odd number 2*i+1.
    candidate = bytearray([1])*(limit//2)
    root = isqrt(limit)
    for p in range(3, root+1, 2):
        if candidate[p//2]:
            first = p*p//2
            candidate[first::p] = bytes((len(candidate)-first+p-1)//p)

    # Restore powers of odd primes, in descending order of the bases.
    for p in range(root if root%2 else root-1, 2, -2):
        if candidate[p//2]:
            power = p*p
            while power <= limit:
                candidate[power//2] = 1
                power *= power

    # Merge the even candidates 2, 4, 16, ... into the ordered stream.
    result, even = 1, 2
    pos = candidate.find(1, 1)
    for _ in range(count):
        odd = 2*pos+1 if pos >= 0 else limit+1
        if even < odd:
            result = result*even % MOD
            even *= even
        elif pos >= 0:
            result = result*odd % MOD
            pos = candidate.find(1, pos+1)
        else:
            raise ValueError("sieve bound too small")
    return result


if __name__ == "__main__":
    print(solve(500500))
