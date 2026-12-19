from math import isqrt


def primes(start, length):
    end = start + length
    composite = bytearray(length)
    for d in range(2, isqrt(end-1)+1):
        first = max(d*d, (start+d-1)//d*d)
        if first < end:
            composite[first-start::d] = b'\1' * ((end-1-first)//d+1)
    return (start+i for i, mark in enumerate(composite) if not mark)


def solve(a, b, k):
    return sum(pow(k-1, -1, p) for p in primes(a, b))


if __name__ == "__main__":
    print(solve(10**9, 10**5, 10**5))
