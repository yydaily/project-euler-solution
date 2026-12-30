from math import isqrt


def floor_sum(n, k, root, low=0):
    if root * root == k:
        return root * (n - low) * (n + low + 1) // 2
    # The current slope is (sqrt(k) + a) / b.
    a, b = 0, 1
    result, sign = 0, 1
    # Both endpoints share the same slope. Equal endpoints cancel.
    while n > low:
        q = (root + a) // b
        c = q*b - a
        m = (isqrt(k*n*n) - c*n) // b
        lower = (isqrt(k*low*low) - c*low) // b
        result += sign * (q * (n - low) * (n + low + 1) // 2 + n*m - low*lower)
        n, low = m, lower
        a, b, sign = c, (k - c*c) // b, -sign
    return result


def count(low, high):
    total = 0
    for k in range(1, high**2 // (low+1)**2 + 1):
        last = isqrt(high**2 // k)
        root = isqrt(k)
        # Perfect squares include an entire line of boundary points.
        points = (last - low) * (high + (root*root == k))
        points -= floor_sum(last, k, root, low)
        total += points if k % 2 else -points
    return total


if __name__ == "__main__":
    print(count(2_000_000, 10**9))
