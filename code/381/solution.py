from math import isqrt


def solve(limit):
    # Index i represents 2*i + 1.
    size = limit // 2
    prime = bytearray(b"\x01") * size
    for p in range(3, isqrt(limit-1) + 1, 2):
        if prime[p//2]:
            start = p*p//2
            prime[start::p] = bytes((size-1-start)//p + 1)

    total = 0
    i = prime.find(b"\x01", 2)
    while i != -1:
        p = 2*i + 1
        total += ((3*p % 8)*p - 3) // 8
        i = prime.find(b"\x01", i+1)
    return total


if __name__ == "__main__":
    print(solve(10**8))
