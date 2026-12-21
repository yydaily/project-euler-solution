def capacity(k, d):
    t = max(0, k - d)
    return 2**k - 2**t + 1 + t


def solve():
    n = 7**10
    total = n * (n - 1) // 2
    for d in range(1, 8):
        k = 0
        while capacity(k, d) < n:
            total += n - capacity(k, d)
            k += 1
    return total


if __name__ == "__main__":
    print(solve())
