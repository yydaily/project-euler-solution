from math import isqrt


def floor_sum(n, k, root):
    if root * root == k:
        return root * n * (n + 1) // 2
    # The current slope is (sqrt(k) + a) / b.
    a, b = 0, 1
    result, sign = 0, 1
    while n:
        q = (root + a) // b
        c = q*b - a
        m = (isqrt(k*n*n) - c*n) // b
        result += sign * (q * n * (n + 1) // 2 + n*m)
        n, a, b, sign = m, c, (k - c*c) // b, -sign
    return result


def count(low, high):
    total = 0
    for k in range(1, high**2 // (low+1)**2 + 1):
        last = isqrt(high**2 // k)
        root = isqrt(k)
        # Perfect squares include an entire line of boundary points.
        points = (last - low) * (high + (root*root == k))
        points -= floor_sum(last, k, root) - floor_sum(low, k, root)
        total += points if k % 2 else -points
    return total


if __name__ == "__main__":
    print(count(2_000_000, 10**9))
