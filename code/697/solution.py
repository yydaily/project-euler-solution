from math import log


def weights(n, x):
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
    return left, right


def probability(n, x):
    left, right = weights(n, x)
    return left/(left+right)


def solve(n):
    x = float(n)
    for _ in range(12):
        left, right = weights(n, x)
        # The derivative is -1/(left+right).
        step = (3*left-right)/4
        x += step
        if abs(step) < 1e-9:
            break
    return x/log(10)


if __name__ == "__main__":
    print(f"{solve(10**7):.2f}")
