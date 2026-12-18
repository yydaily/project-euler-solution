from math import isqrt


def solve(limit):
    composite = bytearray(limit)
    for p in range(2, isqrt(limit - 1) + 1):
        if not composite[p]:
            composite[p*p::p] = bytes([1]) * len(range(p*p, limit, p))
    # k*p must end in 9 for (k*p+1)/10 to be an integer.
    return sum((k*p+1)//10 for r, k in ((1, 9), (3, 3), (7, 7), (9, 1))
               for p in range(11 if r == 1 else r, limit, 10) if not composite[p])


if __name__ == "__main__":
    print(solve(10**7))
