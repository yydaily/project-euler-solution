from math import isqrt, log


def solve(n):
    composite = bytearray(n+1)
    for p in range(2, isqrt(n)+1):
        if not composite[p]:
            composite[p*p::p] = b'\x01' * ((n-p*p)//p + 1)
    fixed = 0.0
    for p in range(3, n+1, 10):
        if not composite[p]:
            fixed += log(p)
    lower = 1
    while lower**3 <= n:
        lower += 1
    nine = [0.0]
    for q in range(9, n//lower+1, 10):
        nine.append(nine[-1] + (0.0 if composite[q] else log(q)))

    prefix, best = 0.0, float('inf')
    for p in range(7, n+1, 10):
        if composite[p]:
            continue
        # Try p as the smallest omitted prime ending in 7.
        if p >= lower:
            best = min(best, prefix+nine[(n//p+1)//10])
        if prefix >= best:
            break
        prefix += log(p)
    return f"{fixed+min(prefix, best):.6f}"


if __name__ == "__main__":
    print(solve(1000000))
