from math import log, sqrt


def probability(n, x):
    # Poisson weights relative to the term at n-1.
    left = weight = 1.0
    for k in range(n-1, 0, -1):
        weight *= k/x
        left += weight
        if weight < 1e-18:
            break
    right = 0.0
    weight = 1.0
    k = n
    while weight >= 1e-18:
        weight *= x/k
        right += weight
        k += 1
    return left/(left+right)


def solve(n):
    lo, hi = n, n+2*sqrt(n)
    for _ in range(50):
        mid = (lo+hi)/2
        if probability(n, mid) > 0.25:
            lo = mid
        else:
            hi = mid
    return (lo+hi)/(2*log(10))


if __name__ == "__main__":
    print(f"{solve(10**7):.2f}")
