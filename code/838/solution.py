from math import isqrt, log


def solve(n):
    composite = bytearray(n+1)
    for p in range(2, isqrt(n)+1):
        if not composite[p]:
            composite[p*p::p] = b'\x01' * ((n-p*p)//p + 1)
    nine = [0.0]*(n+1)
    fixed = 0.0
    for p in range(2, n+1):
        nine[p] = nine[p-1]
        if composite[p]:
            continue
        if p % 10 == 3:
            fixed += log(p)
        if p % 10 == 9:
            nine[p] += log(p)

    prefix, best = 0.0, float('inf')
    for p in range(7, n+1, 10):
        if composite[p]:
            continue
        # Try p as the smallest omitted prime ending in 7.
        if p**3 > n:
            best = min(best, prefix+nine[n//p])
        prefix += log(p)
    return f"{fixed+min(prefix, best):.6f}"


if __name__ == "__main__":
    print(solve(1000000))
