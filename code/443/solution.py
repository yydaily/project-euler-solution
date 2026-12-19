from math import isqrt


def solve(limit):
    if limit < 6:
        return limit + 9
    if limit < 9:
        return limit + 10

    # Index i represents 2*i+1. Reuse this sieve for every jump.
    bound = isqrt(2*limit - 1)
    odd = bytearray(b'\x01') * ((bound + 1)//2)
    for p in range(3, isqrt(bound)+1, 2):
        if odd[p//2]:
            start = p*p//2
            odd[start::p] = bytes((len(odd)-1-start)//p + 1)

    def smallest_factor(x):
        i = 1
        while i >= 0:
            p = 2*i + 1
            if p*p > x:
                break
            if x % p == 0:
                return p
            i = odd.find(1, i+1)
        return x

    n = 9
    while n < limit:
        step = (smallest_factor(2*n - 1) - 1)//2
        if n + step > limit:
            break
        n += step
    return limit + 2*n


if __name__ == "__main__":
    print(solve(10**15))
